package gobotapi

import (
	"github.com/GoBotApiOfficial/gobotapi/logger"
	"github.com/GoBotApiOfficial/gobotapi/types"
	rawTypes "github.com/GoBotApiOfficial/gobotapi/types/raw"
	"github.com/GoBotApiOfficial/gobotapi/utils/concurrency"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type BasicClient struct {
	BotApiConfig        Config
	NoUpdates           bool
	NoNotice            bool
	DownloadRefreshRate time.Duration
	AllowedUpdates      []string
	Beta                bool
	SleepThreshold      int
	MaxGoRoutines       int
	LoggingLevel        logger.LogLevel
	AntiFloodData       map[int64]*rawTypes.AntiFloodData
	logging             Logger
	apiURL              string
	cloningURL          string
	isRunning           atomic.Bool
	client              *http.Client
	handlers            map[string][]any
	requestsMutex       sync.Mutex
	requestsContext     []rawTypes.CancelableContext
	concurrencyManager  *concurrency.Pool
}

type Client struct {
	*BasicClient
	me    *types.BotFullInfo
	Token string
}

type PollingClient struct {
	*Client
	PollingTimeout time.Duration
	lastUpdateID   int
}

type WebhookClient struct {
	*BasicClient
	WebhookConfig *WebhookConfig
	clients       map[string]*types.BotFullInfo
	mutex         sync.RWMutex
}
