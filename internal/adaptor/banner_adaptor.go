package adaptor

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type BannerHandler struct {
	usecase       *usecase.BannerUseCase
	uploadService *utils.UploadService
}

func NewBannerHandler(usecase *usecase.BannerUseCase, uploadService *utils.UploadService) *BannerHandler {
	return &BannerHandler{
		usecase:       usecase,
		uploadService: uploadService,
	}
}

func (h *BannerHandler) Create(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		utils.BadRequestResponse(c, "Image file is required", err.Error())
		return
	}
	defer file.Close()

	if err := utils.ValidateImageFile(file, header); err != nil {
		utils.BadRequestResponse(c, "Invalid image file", err.Error())
		return
	}

	ctx := context.Background()
	uploadResult, err := h.uploadService.UploadImage(ctx, file, header.Filename, "banners")
	if err != nil {
		utils.Error("Failed to upload image", zap.Error(err))
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	req := dto.CreateBannerRequest{
		Title:    c.PostForm("title"),
		Subtitle: c.PostForm("subtitle"),
		ImageURL: uploadResult.URL,
		Path:     c.PostForm("path"),
		IsActive: c.PostForm("is_active") != "false",
		Sequence: 0,
	}

	if seq := c.PostForm("sequence"); seq != "" {
		if seqInt, err := strconv.Atoi(seq); err == nil {
			req.Sequence = seqInt
		}
	}

	if startDate := c.PostForm("start_date"); startDate != "" {
		req.StartDate = &startDate
	}

	if endDate := c.PostForm("end_date"); endDate != "" {
		req.EndDate = &endDate
	}

	if req.Title == "" {
		utils.BadRequestResponse(c, "Title is required", nil)
		return
	}

	response, err := h.usecase.Create(ctx, &req)
	if err != nil {
		utils.Error("Failed to create banner", zap.Error(err))
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Banner created successfully", response)
}

func (h *BannerHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	ctx := context.Background()
	response, err := h.usecase.GetByID(ctx, id)
	if err != nil {
		if err.Error() == "banner not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Banner retrieved successfully", response)
}

func (h *BannerHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	var isActive *bool
	if activeStr := c.Query("is_active"); activeStr != "" {
		active := activeStr == "true"
		isActive = &active
	}

	ctx := context.Background()
	response, err := h.usecase.GetAll(ctx, page, pageSize, isActive)
	if err != nil {
		utils.Error("Failed to get banners", zap.Error(err))
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessWithMeta(c, http.StatusOK, "Banners retrieved successfully", response.Data, response.Pagination)
}

func (h *BannerHandler) Update(c *gin.Context) {
	id := c.Param("id")

	contentType := c.ContentType()
	var req dto.UpdateBannerRequest

	if contentType == "application/json" {
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.BadRequestResponse(c, "Invalid request body", err.Error())
			return
		}
	} else {
		file, header, err := c.Request.FormFile("image")
		if err == nil {
			defer file.Close()

			if err := utils.ValidateImageFile(file, header); err != nil {
				utils.BadRequestResponse(c, "Invalid image file", err.Error())
				return
			}

			ctx := context.Background()
			uploadResult, err := h.uploadService.UploadImage(ctx, file, header.Filename, "banners")
			if err != nil {
				utils.Error("Failed to upload image", zap.Error(err))
				utils.InternalServerErrorResponse(c, err.Error(), nil)
				return
			}

			req.ImageURL = uploadResult.URL
		}

		if title := c.PostForm("title"); title != "" {
			req.Title = title
		}
		if subtitle := c.PostForm("subtitle"); subtitle != "" {
			req.Subtitle = subtitle
		}
		if path := c.PostForm("path"); path != "" {
			req.Path = path
		}
		if seq := c.PostForm("sequence"); seq != "" {
			if seqInt, err := strconv.Atoi(seq); err == nil {
				req.Sequence = &seqInt
			}
		}
		if isActive := c.PostForm("is_active"); isActive != "" {
			active := isActive == "true"
			req.IsActive = &active
		}
		if startDate := c.PostForm("start_date"); startDate != "" {
			req.StartDate = &startDate
		}
		if endDate := c.PostForm("end_date"); endDate != "" {
			req.EndDate = &endDate
		}
	}

	ctx := context.Background()
	response, err := h.usecase.Update(ctx, id, &req)
	if err != nil {
		if err.Error() == "banner not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Banner updated successfully", response)
}

func (h *BannerHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	ctx := context.Background()
	if err := h.usecase.Delete(ctx, id); err != nil {
		if err.Error() == "banner not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Banner deleted successfully", nil)
}

func (h *BannerHandler) GetActiveBanners(c *gin.Context) {
	ctx := context.Background()
	response, err := h.usecase.GetActiveBanners(ctx)
	if err != nil {
		utils.Error("Failed to get active banners", zap.Error(err))
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Active banners retrieved successfully", response)
}
