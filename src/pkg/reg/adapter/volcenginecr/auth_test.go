package volcenginecr

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	volcCR "github.com/volcengine/volcengine-go-sdk/service/cr"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
	"github.com/volcengine/volcengine-go-sdk/volcengine/credentials"
	"github.com/volcengine/volcengine-go-sdk/volcengine/request"
	volcSession "github.com/volcengine/volcengine-go-sdk/volcengine/session"
)

func Test_Modify_nilCR(t *testing.T) {
	c := &volcCredential{}
	err := c.Modify(&http.Request{})
	assert.Error(t, err)
}

func Test_Modify(t *testing.T) {
	config := volcengine.NewConfig().
		WithCredentials(credentials.NewStaticCredentials("", "", "")).
		WithRegion("cn-beijing")
	sess, _ := volcSession.NewSession(config)
	client := volcCR.New(sess)
	c := &volcCredential{client: client}
	err := c.Modify(&http.Request{})
	assert.Error(t, err)
}

// The race detector reports this test when the cached credential is used without the lock
func Test_Modify_sharedCredential(t *testing.T) {
	sess, err := volcSession.NewSession(volcengine.NewConfig().WithRegion("cn-beijing"))
	assert.NoError(t, err)
	client := volcCR.New(sess)
	var calls atomic.Int32
	client.Handlers.Clear() // no request leaves the test
	client.Handlers.Send.PushBack(func(r *request.Request) {
		n := calls.Add(1)
		out := r.Data.(*volcCR.GetAuthorizationTokenOutput)
		out.Username = volcengine.String(fmt.Sprintf("user%d", n))
		out.Token = volcengine.String(fmt.Sprintf("token%d", n))
		out.ExpireTime = volcengine.String(time.Now().Add(time.Hour).Format(time.RFC3339))
	})
	cred := NewAuth(client, "registry")
	modify := func() {
		r := httptest.NewRequest(http.MethodGet, "http://registry.test/v2/", nil)
		assert.NoError(t, cred.Modify(r))
		user, password, _ := r.BasicAuth()
		var n int
		_, err := fmt.Sscanf(user, "user%d", &n)
		assert.NoError(t, err)
		assert.Equal(t, fmt.Sprintf("token%d", n), password, "user and token of one answer")
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			<-start
			modify()
		})
	}
	close(start)
	wg.Wait()

	before := calls.Load()
	modify()
	assert.Equal(t, before, calls.Load(), "the cached credential is used")
}
