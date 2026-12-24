package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/DF-wu/HideReplier/internal/config"
	"github.com/DF-wu/HideReplier/internal/model"
)

const (
	authorIconURL = "https://img.icons8.com/color/144/000000/drupal.png"
	colorKey      = "color"
	avatarURLKey  = "avatar_url"
	thumbnailKey  = "thumbnail"
	imageURLKey   = "imgUrl"

	// With wait=true Discord may return a full message, which we don't retain.
	maxWebhookResponseBytes = 64 << 10
	historyWriteTimeout     = 5 * time.Second
)

var (
	ErrUnknownTarget       = errors.New("unknown discord target")
	ErrStoreUnavailable    = errors.New("unable to reserve serial number")
	ErrDeliveryUnconfirmed = errors.New("discord delivery could not be confirmed")
)

type RateLimitError struct {
	RetryAfter int
}

func (*RateLimitError) Error() string { return "discord rate limit reached" }

type DiscordService struct {
	config config.Config
	store  Store
	client *http.Client
}

type Store interface {
	NextSerial(ctx context.Context) (int, error)
	InsertHistory(ctx context.Context, data model.StoreData) error
	StreamHistory(ctx context.Context, limit int64, fn func(model.StoreData) error) error
}

// NewDiscordService prepares the webhook client. The HTTP transport keeps a
// couple of warm connections to Discord so each post does not pay a fresh
// TLS handshake on a CPU-starved machine.
func NewDiscordService(cfg config.Config, dataStore Store) *DiscordService {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        4,
		MaxIdleConnsPerHost: 2,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}

	return &DiscordService{
		config: cfg,
		store:  dataStore,
		client: &http.Client{
			Timeout:       15 * time.Second,
			Transport:     transport,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// GetVersion returns the configured bot version string exposed to the frontend.
func (s *DiscordService) GetVersion() string {
	return s.config.BotVersion
}

// StreamHistory streams stored anonymous messages sorted by serial number.
func (s *DiscordService) StreamHistory(ctx context.Context, limit int64, fn func(model.StoreData) error) error {
	return s.store.StreamHistory(ctx, limit, func(row model.StoreData) error {
		// Legacy Java rows can contain the actual webhook URL and arbitrary
		// extras, including ip. Only expose known public fields.
		row.DiscordMessage.URL = s.config.HostURL
		extras := make(map[string]string, 4)
		for _, key := range []string{colorKey, avatarURLKey, imageURLKey, thumbnailKey} {
			if value, ok := row.DiscordMessage.Extras[key]; ok {
				extras[key] = value
			}
		}
		row.DiscordMessage.Extras = extras
		return fn(row)
	})
}

// PostAnonymousMessage normalizes the frontend payload, reserves a serial
// number, sends the webhook, and persists the history only after a successful
// dispatch. Requests are fully concurrent: the serial number is reserved
// atomically in the store, so a failed dispatch leaves a gap instead of
// serializing every post behind a global lock.
func (s *DiscordService) PostAnonymousMessage(ctx context.Context, post model.IncomingPost) (model.PostResult, error) {
	normalizedColor, err := validatePost(&post)
	if err != nil {
		return model.PostResult{}, err
	}

	target, err := s.config.ResolveDiscordTarget(post.TargetID)
	if err != nil {
		return model.PostResult{}, ErrUnknownTarget
	}

	normalized := model.ReceivedPost{
		Content:   post.Content,
		Username:  post.Username,
		AvatarURL: post.AvatarURL,
		TTS:       post.TTS,
		TargetID:  target.ID,
		Extras: map[string]string{
			colorKey:     strconv.Itoa(normalizedColor),
			avatarURLKey: post.AvatarURL,
			imageURLKey:  post.ImageURL,
			thumbnailKey: post.Thumbnail,
		},
	}

	reserveCtx, cancelReservation := context.WithTimeout(ctx, 5*time.Second)
	serialNumber, err := s.store.NextSerial(reserveCtx)
	cancelReservation()
	if err != nil {
		return model.PostResult{}, ErrStoreUnavailable
	}
	timestamp := time.Now().Unix()

	payload := model.DiscordWebhookPayload{
		URL:       target.WebhookURL,
		Username:  normalized.Username,
		AvatarURL: normalized.AvatarURL,
		TTS:       normalized.TTS,
		Embeds: []model.DiscordEmbed{
			buildEmbed(s.config, normalized, normalizedColor, serialNumber),
		},
	}

	if err := s.dispatch(ctx, payload); err != nil {
		return model.PostResult{}, err
	}

	normalized.URL = s.config.HostURL

	storeData := model.StoreData{
		TimeStamp:      timestamp,
		SerialNumber:   serialNumber,
		DiscordMessage: normalized,
	}

	// A client disconnect after delivery must not discard the history write,
	// nor should an unavailable database invite a duplicate submission.
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), historyWriteTimeout)
	defer cancel()
	saveErr := s.store.InsertHistory(saveCtx, storeData)
	if saveErr != nil {
		log.Printf("discord delivery #%d confirmed but history write failed", serialNumber)
	}

	return model.PostResult{ReceivedPost: normalized, SerialNumber: serialNumber, HistorySaved: saveErr == nil}, nil
}

func (s *DiscordService) dispatch(ctx context.Context, payload model.DiscordWebhookPayload) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return ErrDeliveryUnconfirmed
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, payload.URL, bytes.NewReader(body))
	if err != nil {
		return ErrDeliveryUnconfirmed
	}
	query := req.URL.Query()
	query.Set("wait", "true")
	req.URL.RawQuery = query.Encode()
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "HideReplier-Go/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		// Transport errors can include the full request URL (a secret).
		return ErrDeliveryUnconfirmed
	}
	defer resp.Body.Close()
	// Drain (bounded) so the connection can be reused by the transport.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxWebhookResponseBytes))

	if resp.StatusCode == http.StatusTooManyRequests {
		limited := &RateLimitError{}
		seconds, err := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64)
		if err == nil && seconds > 0 && seconds <= 86400 {
			limited.RetryAfter = int(math.Ceil(seconds))
		}
		return limited
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return ErrDeliveryUnconfirmed
	}

	return nil
}

func buildEmbed(cfg config.Config, post model.ReceivedPost, normalizedColor int, serialNumber int) model.DiscordEmbed {
	embed := model.DiscordEmbed{
		Title:       post.Username,
		Description: post.Content,
		URL:         cfg.HostURL,
		Color:       normalizedColor,
		Author: &model.EmbedAuthor{
			Name:    "匿名機器人v" + cfg.BotVersion + "（點我去發文）",
			URL:     cfg.HostURL,
			IconURL: authorIconURL,
		},
		Fields: []model.EmbedField{
			{Name: "流水號", Value: strconv.Itoa(serialNumber), Inline: true},
		},
	}
	if thumbnail := post.Extras[thumbnailKey]; thumbnail != "" {
		embed.Thumbnail = &model.EmbedThumbnail{URL: thumbnail}
	}
	if image := post.Extras[imageURLKey]; image != "" {
		embed.Image = &model.EmbedImage{URL: image}
	}
	return embed
}
