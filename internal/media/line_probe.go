package media

import (
	"context"
	"time"
)

// TestServerLine measures endpoint reachability latency without downloading media samples.
func (c *Client) TestServerLine(ctx context.Context, ep Endpoint, lineID string) (ServerLineTest, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	result := ServerLineTest{ID: lineID}
	rtt, err := c.Ping(ctx, ep.Address, ep.AccessToken)
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		result.Error = err.Error()
		return result, err
	}
	result.LatencyMs = rtt
	return result, nil
}
