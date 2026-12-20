package intergrations_test

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/rl404/akatsuki/internal/delivery/consumer"
	"github.com/rl404/akatsuki/internal/delivery/cron"
	"github.com/rl404/akatsuki/internal/delivery/rest/api"
	"github.com/rl404/akatsuki/internal/domain/publisher/entity"
	testUtils "github.com/rl404/akatsuki/tests/utils"
	"github.com/rl404/fairy/cache"
	"github.com/rl404/fairy/pubsub"
	"github.com/rl404/nagato"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

var username = "rl404"
var animeIDs = []int64{1, 5, 4037, 17205}
var userAnimeStatuses = []nagato.UserAnimeStatusType{
	nagato.UserAnimeStatusWatching,
	nagato.UserAnimeStatusCompleted,
	nagato.UserAnimeStatusOnHold,
	nagato.UserAnimeStatusDropped,
	nagato.UserAnimeStatusPlanToWatch,
}

type testSuite struct {
	suite.Suite
	db           *gorm.DB
	cache        cache.Cacher
	ps           pubsub.PubSub
	mux          *chi.Mux
	api          *api.API
	cron         *cron.Cron
	consumer     *consumer.Consumer
	consumedData sync.Map
}

func TestMain(t *testing.T) {
	suite.Run(t, new(testSuite))
}

func (suite *testSuite) SetupSuite() {
	cfg, err := testUtils.GetConfig()
	suite.Require().Nil(err)

	suite.cache, err = testUtils.GetCache(cfg)
	suite.Require().Nil(err)

	suite.ps, err = testUtils.GetPubsub(cfg)
	suite.Require().Nil(err)

	suite.db, err = testUtils.GetDB(cfg)
	suite.Require().Nil(err)

	err = testUtils.DropTables(suite.db)
	suite.Require().Nil(err)

	err = testUtils.MigrateTables(suite.db)
	suite.Require().Nil(err)

	nr, err := newrelic.NewApplication(newrelic.ConfigEnabled(false))
	suite.Require().Nil(err)

	service := testUtils.GetService(cfg, suite.db, suite.cache, suite.ps)

	suite.mux = chi.NewRouter()
	suite.api = api.New(service, nr)
	suite.api.Register(suite.mux)

	suite.cron = cron.New(service, nr)
	suite.consumer = consumer.New(service, suite.ps, testUtils.PubsubTopic)

	suite.ps.Use(suite.consumedDataHook)

	err = suite.consumer.Subscribe()
	suite.Require().Nil(err)

	err = suite.consumer.Subscribe()
	suite.Require().Nil(err)

	err = suite.consumer.Subscribe()
	suite.Require().Nil(err)

	err = suite.cron.Fill(1)
	suite.Require().Nil(err)

	suite.waitAnimeParsed()

	_, err = service.UpdateUserAnime(context.Background(), username)
	suite.Require().Nil(err)

	suite.waitUserAnimeParsed()
}

func (suite *testSuite) TearDownSuite() {
	err := suite.ps.Close()
	suite.Require().Nil(err)

	err = suite.cache.Close()
	suite.Require().Nil(err)

	err = testUtils.DropTables(suite.db)
	suite.Require().Nil(err)

	db, err := suite.db.DB()
	suite.Require().Nil(err)

	err = db.Close()
	suite.Require().Nil(err)
}

func (suite *testSuite) TestCronUpdate() {
	err := suite.cron.Update(1)
	suite.Require().Nil(err)
}

func (suite *testSuite) consumedDataHook(next pubsub.HandlerFunc) pubsub.HandlerFunc {
	return func(ctx context.Context, message []byte) error {
		var msg entity.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			return err
		}

		// Skip unrelated message.
		switch msg.Type {
		case entity.TypeParseAnime:
			if !slices.Contains(animeIDs, msg.ID) {
				return nil
			}
		case entity.TypeParseUserAnime:
			if msg.Username != username {
				return nil
			}
		}

		// Flag consumed data.
		defer func() {
			switch msg.Type {
			case entity.TypeParseAnime:
				suite.consumedData.Store(msg.ID, true)
			case entity.TypeParseUserAnime:
				suite.consumedData.Store(msg.Status, true)
			}
		}()

		return next(ctx, message)
	}
}
