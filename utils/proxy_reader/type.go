package proxy_reader

import (
	rawTypes "github.com/GoBotApiOfficial/gobotapi/types/raw"
	"io"
	"sync/atomic"
	"time"
)

type ProxyReader struct {
	io.Reader
	processed   atomic.Int64
	callable    rawTypes.ProgressCallable
	finish      chan bool
	refreshRate time.Duration
	totalBytes  int64
}
