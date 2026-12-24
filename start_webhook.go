package gobotapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/GoBotApiOfficial/gobotapi/methods"
	"github.com/GoBotApiOfficial/gobotapi/types"
	"net"
	"net/http"
)

func (ctx *WebhookClient) Start() error {
	if ctx.isRunning.Load() {
		return errors.New("client is already running")
	}
	if ctx.clients == nil {
		ctx.clients = make(map[string]*types.BotFullInfo)
	}
	if ctx.WebhookConfig.Config.IsLocalWebHookServer {
		ctx.BasicClient.cloningURL = fmt.Sprintf(
			"http://%s:%d/",
			ctx.WebhookConfig.Config.HostName,
			ctx.WebhookConfig.Config.Port,
		)
	} else {
		ctx.BasicClient.cloningURL = fmt.Sprintf(
			"https://%s:%d/",
			ctx.WebhookConfig.Config.HostName,
			ctx.WebhookConfig.Config.Port,
		)
	}
	ctx.BasicClient.setup()
	if ctx.NoUpdates {
		return nil
	}
	ctx.WebhookConfig.server = &http.Server{
		Addr: ctx.WebhookConfig.GetAddress(),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.URL.Query().Get("token")
			if r.URL.Path != "/" || r.Method != "POST" || len(token) == 0 {
				http.NotFound(w, r)
				return
			}
			var update types.Update
			err := json.NewDecoder(r.Body).Decode(&update)
			if err != nil {
				errMsg, _ := json.Marshal(map[string]string{"error": "Unable to parse update"})
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(errMsg)
				return
			}
			me, err := ctx.getBotInfo(token)
			if err != nil {
				http.Error(w, "Unable to authenticate the bot", http.StatusBadGateway)
				return
			}
			tmpC := &Client{me: me, Token: token}
			ctx.logging.Info(tmpC, "Received", 1, "updates")
			ctx.logging.Debug(tmpC, "Received:", update)
			ctx.handleUpdate(me, token, update)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
		}),
	}
	listener, err := net.Listen("tcp", ctx.WebhookConfig.GetAddress())
	if err != nil {
		ctx.BasicClient.Stop()
		return err
	}
	ctx.logging.Warn(nil, "Webhook server started at", ctx.WebhookConfig.GetAddress())
	server := ctx.WebhookConfig.server
	if len(ctx.WebhookConfig.CertificateFile) > 0 && len(ctx.WebhookConfig.KeyFile) > 0 {
		go func() {
			ctx.logServeError(server.ServeTLS(listener, ctx.WebhookConfig.CertificateFile, ctx.WebhookConfig.KeyFile))
		}()
	} else {
		go func() {
			ctx.logServeError(server.Serve(listener))
		}()
	}
	return nil
}

func (ctx *WebhookClient) logServeError(err error) {
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		ctx.logging.Error(nil, "Webhook server stopped:", err.Error())
	}
}

// getBotInfo returns the cached info of the bot owning the token, the mutex
// is not held during the request, so a slow token can't block the others.
func (ctx *WebhookClient) getBotInfo(token string) (*types.BotFullInfo, error) {
	ctx.mutex.RLock()
	me := ctx.clients[token]
	ctx.mutex.RUnlock()
	if me != nil {
		return me, nil
	}
	ctx.logging.Info(nil, "Connecting...")
	client := &Client{
		Token:       token,
		BasicClient: ctx.BasicClient,
	}
	res, err := client.Invoke(&methods.GetMe{})
	if err != nil {
		return nil, err
	}
	info := res.Result.(types.BotFullInfo)
	ctx.mutex.Lock()
	ctx.clients[token] = &info
	ctx.mutex.Unlock()
	ctx.logging.Info(&Client{me: &info}, "Connected")
	return &info, nil
}
