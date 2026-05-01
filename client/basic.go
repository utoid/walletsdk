package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/utoid/walletsdk/id"
	"github.com/utoid/walletsdk/types"
)

type PrivateKey interface {
	Sign([]byte) string
	Public() string
}

type BasicClient struct {
	options    *clientOptions
	transport  http.RoundTripper
	cli        *http.Client
	privateKey PrivateKey
}

type clientOptions struct {
	debug   bool
	logger  *slog.Logger
	timeout time.Duration
	private PrivateKey
}

type clientOptionFunc func(*clientOptions)

func (f clientOptionFunc) applyToClient(opts *clientOptions) {
	f(opts)
}

type Option interface {
	applyToClient(*clientOptions)
}

func WithDebug(debug bool) Option {
	return clientOptionFunc(func(options *clientOptions) {
		options.debug = debug
	})
}

func WithLogger(logger *slog.Logger) Option {
	return clientOptionFunc(func(options *clientOptions) {
		options.logger = logger
	})
}

func WithTimeout(timeout time.Duration) Option {
	return clientOptionFunc(func(options *clientOptions) {
		options.timeout = timeout
	})
}

func WithTransportPrivateKey(private PrivateKey) Option {
	return clientOptionFunc(func(options *clientOptions) {
		options.private = private
	})
}

func defaultOptions() clientOptions {
	return clientOptions{}
}

func NewBasicClient(transport http.RoundTripper, opts ...Option) (*BasicClient, error) {
	options := defaultOptions()
	for _, opt := range opts {
		if opt != nil {
			opt.applyToClient(&options)
		}
	}

	if options.timeout == 0 {
		options.timeout = 45 * time.Second
	}

	level := slog.LevelInfo
	if options.debug {
		level = slog.LevelDebug
	}

	if options.logger == nil {
		options.logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: true, Level: level}))
	}

	if transport == nil {
		options.logger.Error("should set transport for basic client")
		return nil, errors.New("transport is nil")
	}

	if options.private == nil {
		options.logger.Error("should set PrivateKey for basic client")
		return nil, errors.New("private key is nil")
	}

	return &BasicClient{
		options:   &options,
		transport: transport,
		cli: &http.Client{
			Transport: transport,
			Timeout:   options.timeout,
		},
		privateKey: options.private,
	}, nil
}

func (c *BasicClient) Call(ctx context.Context, callPath string, reqVar, respVar any) error {
	c.options.logger.Debug("call", "path", callPath, "req", summarizeForLog(reqVar))
	requestBody := bytes.NewBuffer(nil)
	if err := json.NewEncoder(requestBody).Encode(reqVar); err != nil {
		return err
	}

	sign := c.privateKey.Sign(requestBody.Bytes())

	var body io.Reader = requestBody
	walletUrl := fmt.Sprintf("http://%s", types.WalletDomain)
	u, _ := url.JoinPath(walletUrl, callPath)
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, body)
	if err != nil {
		return err
	}
	reqId := id.NewIdFromTimestamp(time.Now(), types.ReqIDType).String()
	req.Header.Set(types.ReqIdHeader, reqId)
	req.Header.Set(types.SignHeader, sign)
	req.Header.Set(types.FromHeader, c.privateKey.Public())
	req.Header.Set("Content-Type", "application/json")
	c.options.logger.Debug("rpc request", "callPath", callPath, "args", summarizeForLog(reqVar), "bodyBytes", requestBody.Len())
	resp, err := c.cli.Do(req)
	if err != nil {
		c.options.logger.Debug("rpc Transmission response error", "callPath", callPath, "error", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		c.options.logger.Debug("rpc response", "callPath", callPath, "error", "unauthorized")
		return types.ErrInvalidSigned
	} else if resp.StatusCode >= http.StatusBadRequest && resp.StatusCode != http.StatusBadRequest &&
		resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusInternalServerError {
		c.options.logger.Debug("rpc response", "callPath", callPath, "error", "server returned HTTP error", "statusCode", resp.StatusCode)
		return fmt.Errorf("server returned HTTP error %d", resp.StatusCode)
	}

	// not found, bad request, server error, some information in requestBody

	var reader io.Reader = resp.Body
	debugBuffer := bytes.NewBuffer(nil)
	if c.options.debug {
		reader = io.TeeReader(resp.Body, debugBuffer)
	}
	var jsonResp types.Response
	if err := json.NewDecoder(reader).Decode(&jsonResp); err != nil {
		// couldn't parse reply from server
		c.options.logger.Debug("rpc response error", "callPath", callPath, "error", err, "content", previewLogBytes(debugBuffer.Bytes()))
		return err
	}

	if jsonResp.Error != nil {
		c.options.logger.Debug("rpc intern error", "callPath", callPath, "error", jsonResp.Error, "content", previewLogBytes(debugBuffer.Bytes()))
		return jsonResp.Error
	}

	if respVar != nil {
		if err := json.Unmarshal(jsonResp.Result, respVar); err != nil {
			c.options.logger.Debug("rpc response error", "callPath", callPath, "error", err, "content", previewLogBytes(jsonResp.Result))
			return err
		}
	}
	c.options.logger.Debug("rpc response reply", "callPath", callPath, "reply", previewLogBytes(debugBuffer.Bytes()))
	return nil
}

const maxLogPreviewBytes = 2048

func summarizeForLog(v any) string {
	if v == nil {
		return ""
	}
	if body, err := json.Marshal(v); err == nil {
		return previewLogBytes(body)
	}
	return truncateLogString(fmt.Sprintf("%v", v))
}

func previewLogBytes(body []byte) string {
	return truncateLogString(string(body))
}

func truncateLogString(value string) string {
	if len(value) <= maxLogPreviewBytes {
		return value
	}
	return value[:maxLogPreviewBytes] + "...(truncated)"
}
