package api

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/kandev/kandev/internal/common/officerelay"
)

const officeRelayRoute = officerelay.RoutePrefix + "/*path"

func (s *Server) registerOfficeRelay() {
	if s.cfg.OfficeAPIRelay && s.mcpBackendClient != nil {
		s.router.Any(officeRelayRoute, s.handleOfficeRelay)
	}
}

// handleOfficeRelay sends one Office command line request to the backend over
// the agent stream. The backend authenticates and authorizes the request.
func (s *Server) handleOfficeRelay(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, officerelay.MaxBodyBytes))
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{errKey: "request body could not be read or is too large"})
		return
	}
	var resp officerelay.Response
	err = s.mcpBackendClient.RequestPayload(c.Request.Context(), officerelay.Action, officerelay.Request{
		Method:        c.Request.Method,
		Path:          c.Request.URL.EscapedPath()[len(officerelay.RoutePrefix):],
		Query:         c.Request.URL.RawQuery,
		ContentType:   c.ContentType(),
		Authorization: c.GetHeader("Authorization"),
		RunID:         c.GetHeader("X-Kandev-Run-Id"),
		Body:          body,
	}, &resp)
	if err != nil || resp.Status < http.StatusOK {
		s.logger.Warn("office API relay request failed", zap.Error(err))
		c.JSON(http.StatusBadGateway, gin.H{errKey: "Kandev did not answer the request; check current state before retrying"})
		return
	}
	c.Data(resp.Status, resp.ContentType, resp.Body)
}
