package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManager_GenerateAndParse_TypeIsolation(t *testing.T) {
	mgr := NewManager("unit-test-secret-32-bytes-minimum!", "gomanager", 15*time.Minute, 24*time.Hour)

	pair, err := mgr.GeneratePair(42, "alice")
	require.NoError(t, err)
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)
	assert.NotEqual(t, pair.AccessJTI, pair.RefreshJTI)

	// Access Token 校验通过
	accessClaims, err := mgr.Parse(pair.AccessToken, TokenTypeAccess)
	require.NoError(t, err)
	assert.Equal(t, uint64(42), accessClaims.UserID)
	assert.Equal(t, "alice", accessClaims.Username)
	assert.Equal(t, TokenTypeAccess, accessClaims.TokenType)
	assert.Greater(t, RemainingTTL(accessClaims), time.Minute)

	// 严格类型隔离：禁止拿 Refresh Token 当 Access Token 使用
	_, err = mgr.Parse(pair.RefreshToken, TokenTypeAccess)
	assert.Error(t, err)

	// 严格类型隔离：禁止拿 Access Token 当 Refresh Token 使用
	_, err = mgr.Parse(pair.AccessToken, TokenTypeRefresh)
	assert.Error(t, err)

	// Refresh Token 按预期类型解析通过
	refreshClaims, err := mgr.Parse(pair.RefreshToken, TokenTypeRefresh)
	require.NoError(t, err)
	assert.Equal(t, uint64(42), refreshClaims.UserID)
	assert.Equal(t, TokenTypeRefresh, refreshClaims.TokenType)
}

func TestManager_ExpiredAndTamperedToken(t *testing.T) {
	shortMgr := NewManager("secret-a", "gomanager", -1*time.Second, -1*time.Second)
	pair, err := shortMgr.GeneratePair(1, "admin")
	require.NoError(t, err)

	_, err = shortMgr.Parse(pair.AccessToken, TokenTypeAccess)
	assert.Error(t, err, "expired token must be rejected")

	// 不同密钥签名的令牌必须验签失败
	otherMgr := NewManager("secret-b", "gomanager", time.Hour, time.Hour)
	validPair, err := otherMgr.GeneratePair(1, "admin")
	require.NoError(t, err)

	_, err = shortMgr.Parse(validPair.AccessToken, TokenTypeAccess)
	assert.Error(t, err, "token signed with different secret must be rejected")
}
