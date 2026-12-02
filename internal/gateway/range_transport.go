package gateway

import (
	"context"
	"io"
	"net/http"
)

// Scope lookahead independently of a single downstream request while honoring unregister.
type chunkTransport struct {
	base    http.RoundTripper
	session *activeSession
}

func (t chunkTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, cancel := requestContext(req.Context(), t.session)
	resp, err := t.base.RoundTrip(req.WithContext(ctx))
	if err != nil {
		cancel()
		return nil, err
	}
	resp.Body = &chunkBody{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

type chunkBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *chunkBody) Close() error {
	defer b.cancel()
	return b.ReadCloser.Close()
}
