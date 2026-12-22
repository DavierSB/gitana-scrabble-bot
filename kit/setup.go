package kit

import (
	"errors"
	"sync"

	"github.com/rs/zerolog"

	"github.com/domino14/macondo/ai/bot"
	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/config"
	"github.com/domino14/macondo/game"
)

const Lexicon = "FILE2017"

const distribution = "spanish"

const ttableMemFraction = 0.05

var ErrNotReady = errors.New("kit sin inicializar: llama a Init primero")

var (
	once      sync.Once
	setupErr  error
	cfg       *config.Config
	botConfig *bot.BotConfig
	rules     *game.GameRules
)

func Init() error {
	once.Do(func() { setupErr = setUp() })
	return setupErr
}

func ready() error {
	if rules == nil {
		return ErrNotReady
	}
	return nil
}

func setUp() error {
	zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	data, err := linkData()
	if err != nil {
		return err
	}
	botConfig = &bot.BotConfig{Config: *newConfig(data)}
	cfg = &botConfig.Config
	rules, err = newRules(cfg)
	return err
}

func newConfig(data string) *config.Config {
	c := config.DefaultConfig()
	c.Set(config.ConfigDataPath, data)
	c.Set(config.ConfigDefaultLexicon, Lexicon)
	c.Set(config.ConfigDefaultLetterDistribution, distribution)
	c.Set(config.ConfigTtableMemFraction, ttableMemFraction)
	return c
}

func newRules(c *config.Config) (*game.GameRules, error) {
	return game.NewBasicGameRules(c, Lexicon, board.CrosswordGameLayout, distribution,
		game.CrossScoreAndSet, game.VarClassic)
}
