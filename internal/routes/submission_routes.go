package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/lu/softcompt/internal/handler"
	"github.com/lu/softcompt/internal/middleware"
)

func SubmissionRoutes(
	rg *gin.RouterGroup,
	submissionHandler *handler.SubmissionHandler,
) {

	submission := rg.Group(
		"/submissions",
	)

	submission.Use(
		middleware.JWTAuth(),
	)

	submission.POST(
		"",
		submissionHandler.Create,
	)

	submission.GET(
		"",
		submissionHandler.GetAll,
	)
}
