package controllers

import (
	"backend/database"
	"backend/models"
	services "backend/service"
	"backend/utils"
	"encoding/json"

	"github.com/gin-gonic/gin"
)

type Request struct {
	Country    string `json:"country"`
	Topic      string `json:"topic"`
	Difficulty string `json:"difficulty"`
	Language   string `json:"language"`
}

func GenerateMCQ(c *gin.Context) {
	apiKey := c.GetHeader("OpenAI-Key")
	if apiKey == "" {
		utils.Error(c, "OpenAI key missing")
		return
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, "Invalid request")
		return
	}

	prompt := `
Generate 10 multiple choice questions in JSON format.
Country: ` + req.Country + `
Topic: ` + req.Topic + `
Difficulty: ` + req.Difficulty + `
Language: ` + req.Language + `
Each question must have 4 options and correctIndex.
`

	raw, err := services.GenerateMCQ(apiKey, prompt)
	if err != nil {
		utils.Error(c, "MCQ generation failed")
		return
	}

	var mcqs []models.MCQ
	json.Unmarshal([]byte(raw), &mcqs)

	for i := range mcqs {
		mcqs[i].Country = req.Country
		mcqs[i].Topic = req.Topic
		mcqs[i].Difficulty = req.Difficulty
		mcqs[i].Language = req.Language
		database.DB.Create(&mcqs[i])
	}

	utils.Success(c, mcqs)
}
