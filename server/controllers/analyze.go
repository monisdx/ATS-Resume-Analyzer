package controllers

import (
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/monisdx/ATS-Resume-Analyzer/server/services"
	"gorm.io/gorm"
)

const maxResumeSizeBytes = 5 * 1024 * 1024 // 5 MB

type AnalyzeResumeInput struct {
	CompanyName    string                `form:"company_name" validate:"required"`
	JobRole        string                `form:"job_role" validate:"required"`
	JobDescription string                `form:"job_description" validate:"required"`
	Resume         *multipart.FileHeader `form:"resume" validate:"required"`
}

func validateResumeFile(fileHeader *multipart.FileHeader) string {
	if fileHeader.Size == 0 {
		return "Resume file is empty"
	}
	if fileHeader.Size > maxResumeSizeBytes {
		return "Resume file exceeds maximum size of 5 MB"
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if ext != ".pdf" && ext != ".doc" && ext != ".docx" {
		return "Unsupported file format. Allowed: .pdf, .doc, .docx"
	}
	return ""
}

func AnalyzeResume(db *gorm.DB) gin.HandlerFunc {
	validate := validator.New()

	return func(c *gin.Context) {
		var input AnalyzeResumeInput
		if err := c.ShouldBind(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data", "details": err.Error()})
			return
		}

		input.CompanyName = strings.TrimSpace(input.CompanyName)
		input.JobRole = strings.TrimSpace(input.JobRole)
		input.JobDescription = strings.TrimSpace(input.JobDescription)

		if err := validate.Struct(input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed: all fields are required", "details": err.Error()})
			return
		}

		if errMsg := validateResumeFile(input.Resume); errMsg != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
			return
		}

		aiResponse, err := services.CallAnalyzeResume(c.Request.Context(), input.Resume, input.JobDescription)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, aiResponse)
	}
}
