package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rpg-encounter-calculator/cmd/constants"
	"github.com/rpg-encounter-calculator/cmd/types"
)

func ListTreasures(c *gin.Context) {
	queryParams := c.Request.URL.Query()
	cr, speed, hasFilters := getQueryParams(queryParams)
	c.IndentedJSON(http.StatusOK, constants.Treasures)
}

func getQueryParams(queryParams map[string][]string) (int8, types.ProgressionSpeed, bool) {
	challengeRating, ok := queryParams["cr"]
	progressionSpeed, ok2 := queryParams["speed"]
	if !ok || len(challengeRating) == 0 {
		return 0, types.ProgressionSpeed(""), false
	}
	var cr int8
	_, err := fmt.Sscan(challengeRating[0], &cr)
	if err != nil {
		return 0, types.ProgressionSpeed(""), false
	}
	var speed types.ProgressionSpeed
	if ok2 && len(progressionSpeed) > 0 {
		speed = types.ProgressionSpeed(progressionSpeed[0])
	}
	return cr, speed, true
}

func filterTreasuresBySpeed(treasures constants.TreasurePerCR, speed types.ProgressionSpeed) constants.TreasurePerCR {
	filteredTreasures := make(constants.TreasurePerCR)
	for cr, speeds := range treasures {
		if amount, exists := speeds[speed]; exists {
			filteredTreasures[cr] = map[types.ProgressionSpeed]int{
				speed: amount,
			}
		}
	}
	return filteredTreasures
}

func getTreasuresByCR(treasures constants.TreasurePerCR, cr int8) constants.TreasurePerCR {
	if amount, exists := treasures[cr]; exists {
		return constants.TreasurePerCR{
			cr: amount,
		}
	}
	return constants.TreasurePerCR{}
}
