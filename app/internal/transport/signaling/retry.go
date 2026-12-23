package signaling

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

func (link *connection) limited(response *http.Response) string {
	if link.receiver == nil {
		return reasonLimited
	}

	// 仲介先は同じ回線の要求を60秒単位で制限する。
	delay := time.Minute

	value := response.Header.Get("Retry-After")
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		delay = max(delay, time.Duration(seconds)*time.Second)
	} else if until, err := http.ParseTime(value); err == nil {
		delay = max(delay, until.Sub(time.Now().Truncate(time.Second)))
	}

	link.retryAfter = delay

	return reasonLimited
}

type retryAttempt struct {
	link *connection
	flow *session.Exchange
	ending
}

func (c *Client) waitRetry(ctx context.Context, retry retryAttempt) bool {
	limited := retry.reason == reasonLimited && retry.link.retryAfter > 0
	if ctx.Err() != nil || (!limited && retry.reason != reasonFailed && retry.reason != reasonBusy) {
		return false
	}

	delay := retry.flow.Retry()
	if delay == 0 {
		return false
	}

	var online chan struct{}

	if limited {
		// 回線が戻っても仲介先の制限は解除されない。
		delay = retry.link.retryAfter
		retry.link.retryAfter = 0
	} else {
		online = make(chan struct{})
	}

	c.mu.Lock()
	retry.link.online = online
	c.status(retry.link.startup, "starting")
	c.mu.Unlock()
	retry.notify("retry", strconv.Itoa(int(delay/time.Second)))

	select {
	case <-ctx.Done():
		return false
	case <-online:
	case <-time.After(delay):
	}

	return true
}

// 署名中に試行期限を迎えた場合は、次の試行で新しい要求を取得する。
// 登録の失効や鍵の不一致は、期限と重なっても再試行しない。
func signatureFailure(ctx context.Context, err error, failure string) string {
	if err == nil {
		err = ctx.Err()
	}

	if err == nil {
		return ""
	}

	if errors.Is(err, ErrInUse) {
		return "in_use"
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return reasonFailed
	}

	return failure
}
