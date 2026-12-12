package store

import (
	"context"
	"testing"

	"github.com/DF-wu/HideReplier/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestHistoryUsesPublicProjection(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("full and recent queries", func(mt *mtest.T) {
		store := MongoStore{historyCol: mt.Coll}
		for _, limit := range []int64{0, 3} {
			mt.AddMockResponses(mtest.CreateCursorResponse(0, "db.history", mtest.FirstBatch))
			if err := store.StreamHistory(context.Background(), limit, func(model.StoreData) error { return nil }); err != nil {
				mt.Fatal(err)
			}
			cmd := mt.GetStartedEvent().Command
			var projection bson.Raw
			if limit > 0 {
				pipeline := cmd.Lookup("pipeline").Array()
				if pipeline.Lookup("0", "$sort", "serialNumber").AsInt64() != -1 ||
					pipeline.Lookup("1", "$limit").AsInt64() != limit ||
					pipeline.Lookup("3", "$sort", "serialNumber").AsInt64() != 1 ||
					cmd.Lookup("cursor", "batchSize").AsInt64() != historyBatchSize {
					mt.Fatalf("unexpected recent history query: %s", cmd)
				}
				projection = pipeline.Lookup("2", "$project").Document()
			} else {
				if cmd.Lookup("batchSize").AsInt64() != historyBatchSize || cmd.Lookup("sort", "serialNumber").AsInt64() != 1 {
					mt.Fatalf("unexpected full history query: %s", cmd)
				}
				projection = cmd.Lookup("projection").Document()
			}
			for _, key := range []string{"posterIp", "discordMessage", "discordMessage.url", "discordMessage.extras", "discordMessage.extras.ip"} {
				if projection.Lookup(key).Type != 0 {
					mt.Fatalf("unexpected projection of %s", key)
				}
			}
			for _, key := range []string{"serialNumber", "discordMessage.content", "discordMessage.extras.color"} {
				if projection.Lookup(key).AsInt64() != 1 {
					mt.Fatalf("missing public field %s", key)
				}
			}
		}
	})
}

func TestInitCounter(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("existing ID preserved", func(mt *mtest.T) {
		id := primitive.NewObjectID()
		mt.AddMockResponses(mtest.CreateCursorResponse(0, "db.Counter", mtest.FirstBatch,
			bson.D{{Key: "_id", Value: id}, {Key: "counter", Value: 3599}}))
		store := MongoStore{counterCol: mt.Coll}
		if err := store.initCounter(context.Background()); err != nil {
			mt.Fatal(err)
		}
		if store.counterID != id || len(mt.GetAllStartedEvents()) != 1 {
			mt.Fatal("must use the existing ID without writing")
		}
	})

	mt.Run("both first boot instances upsert the same key", func(mt *mtest.T) {
		for i := 0; i < 2; i++ {
			mt.AddMockResponses(
				mtest.CreateCursorResponse(0, "db.Counter", mtest.FirstBatch),
				mtest.CreateSuccessResponse(bson.E{Key: "n", Value: 1}),
			)
			store := MongoStore{counterCol: mt.Coll}
			if err := store.initCounter(context.Background()); err != nil {
				mt.Fatal(err)
			}
			mt.GetStartedEvent() // find
			write := mt.GetStartedEvent()
			if write == nil || write.CommandName != "update" {
				mt.Fatal("missing upsert after empty find")
			}
			update := write.Command.Lookup("updates", "0").Document()
			if store.counterID != "serial" || update.Lookup("q", "_id").StringValue() != store.counterID ||
				!update.Lookup("upsert").Boolean() || update.Lookup("u", "$setOnInsert", "counter").AsInt64() != 0 {
				mt.Fatalf("unexpected first boot update: %v", update)
			}
		}
	})
}
