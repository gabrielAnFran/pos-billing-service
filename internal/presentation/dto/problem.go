// Package dto holds request/response payloads for the HTTP layer, including
// RFC 7807 problem+json error responses.
package dto

import "github.com/gin-gonic/gin"

type Problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func WriteProblem(c *gin.Context, status int, typ, title, detail string) {
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(status, Problem{
		Type:   typ,
		Title:  title,
		Status: status,
		Detail: detail,
	})
}
