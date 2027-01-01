package filehash

import (
	"net/http"

	"github.com/WeatherGod3218/storem-cloud-server/internal/auth"
	"github.com/WeatherGod3218/storem-cloud-server/internal/database"
	"github.com/WeatherGod3218/storem-cloud-server/internal/logging"
	"github.com/WeatherGod3218/storem-cloud-server/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// ConfirmVideoHash godoc
//
// @Summary      Updates a videos hash
// @Description  Updates a given videoID's hash
// @Tags         videos
// @Accept       json
// @Produce      json
// @Param        request  body      models.ChangeVideoHashRequest  true  "The Filename and the Hash associated"
// @Success      204 "No Content"
// @Failure      400      {object}  models.ErrorResponse
// @Router       /api/v2/hash [put]
func ConfirmVideoHash(c *gin.Context) {

	videoHash := c.Query("hash")
	if videoHash == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Missing hash parameter",
		})
		return
	}

	exists, err := database.ConfirmFileHash(videoHash)
	if err != nil {
		logging.Logger.WithFields(logrus.Fields{"error": err, "module": "v2/api/videos", "method": "ChangeVideoHash"}).Warning("failed to change description in database")
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Unable to process request!",
		})
		return
	}

	if !exists {
		c.Status(http.StatusNoContent)
		return
	}

	c.Status(http.StatusFound)
}

// ChangeVideoHash godoc
//
// @Summary      Updates a videos hash
// @Description  Updates a given videoID's hash
// @Tags         videos
// @Accept       json
// @Produce      json
// @Param        request  body      models.ChangeVideoHashRequest  true  "The Filename and the Hash associated"
// @Success      204 "No Content"
// @Failure      400      {object}  models.ErrorResponse
// @Router       /api/v2/hash [put]
func ChangeVideoHash(c *gin.Context) {
	var req models.ChangeVideoHashRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logging.Logger.WithFields(logrus.Fields{"error": err, "module": "v2/api/videos", "method": "ChangeVideoHash"}).Warning("failed to bind JSON")
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Unable to process request!",
		})
		return
	}

	if err := database.ChangeVideoHash(req.Filename, req.FileHash); err != nil {
		logging.Logger.WithFields(logrus.Fields{"error": err, "module": "v2/api/videos", "method": "ChangeVideoHash"}).Warning("failed to change description in database")
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Unable to process request!",
		})
		return
	}

	c.Status(http.StatusNoContent)
}

func Routes(r *gin.RouterGroup) {

	hashR := r.Group("/hash", auth.ApiKeyMiddleware())
	hashR.PUT("", ChangeVideoHash)
	hashR.GET("", ConfirmVideoHash)
}
