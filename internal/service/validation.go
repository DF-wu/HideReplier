package service

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/DF-wu/HideReplier/internal/model"
)

var ErrInvalidPost = errors.New("invalid post")

// Use the same units as the browser's maxlength and JavaScript string.length.
func textLength(value string) int {
	n := 0
	for _, r := range value {
		n += utf16.RuneLen(r)
	}
	return n
}

func validatePost(post *model.IncomingPost) (int, error) {
	post.Username = strings.TrimSpace(post.Username)
	if post.Username == "" || textLength(post.Username) > 80 ||
		strings.TrimSpace(post.Content) == "" || textLength(post.Content) > 4096 {
		return 0, ErrInvalidPost
	}

	for _, media := range []*string{&post.AvatarURL, &post.ImageURL, &post.Thumbnail} {
		*media = strings.TrimSpace(*media)
		if *media == "" {
			continue
		}
		u, err := url.Parse(*media)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
			return 0, ErrInvalidPost
		}
		if port := u.Port(); port != "" {
			if _, err := strconv.ParseUint(port, 10, 16); err != nil {
				return 0, ErrInvalidPost
			}
		}
	}
	return normalizeColor(post.Color)
}

func normalizeColor(value string) (int, error) {
	hex := strings.TrimPrefix(value, "#")
	if len(hex) != 6 {
		return 0, ErrInvalidPost
	}
	parsed, err := strconv.ParseUint(hex, 16, 24)
	if err != nil {
		return 0, ErrInvalidPost
	}
	return int(parsed), nil
}
