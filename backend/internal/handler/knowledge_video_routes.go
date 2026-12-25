package handler

import (
	"errors"
	"io"
	"net/http"

	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// 知识视频模式路由：分集素材绑定与项目 ZIP 导入。业务校验与归属检查全部在 service 内完成。
const knowledgeVideoZipBodyLimit = 1 << 30 // 1GB

// readUploadedZip 读取 multipart 表单里的 ZIP 文件并限制请求体大小；失败时已写出错误响应。
func readUploadedZip(c *gin.Context) ([]byte, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, knowledgeVideoZipBodyLimit)
	file, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			fail(c, http.StatusBadRequest, errors.New("ZIP 文件过大，单个压缩包不能超过 1GB"))
			return nil, false
		}
		fail(c, http.StatusBadRequest, errors.New("请选择要导入的 ZIP 文件"))
		return nil, false
	}
	stream, err := file.Open()
	if err != nil {
		fail(c, http.StatusBadRequest, errors.New("ZIP 文件无法读取"))
		return nil, false
	}
	data, readErr := io.ReadAll(stream)
	closeErr := stream.Close()
	if readErr != nil || closeErr != nil {
		fail(c, http.StatusBadRequest, errors.New("ZIP 文件读取失败"))
		return nil, false
	}
	return data, true
}

func registerKnowledgeVideoRoutes(r *gin.RouterGroup, svc *service.Service) {
	r.GET("/dramas/:id/episodes/:episodeId/assets", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.EpisodeAssets(userID, c.Param("id"), c.Param("episodeId"))
	}))
	r.POST("/dramas/:id/episodes/:episodeId/assets", dramaRoute(svc, 64<<10, func(c *gin.Context, userID string) (any, error) {
		var req service.CreateEpisodeAssetRequest
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.CreateEpisodeAsset(userID, c.Param("id"), c.Param("episodeId"), req)
	}))
	r.PATCH("/dramas/:id/episodes/:episodeId/assets/:assetId", dramaRoute(svc, 64<<10, func(c *gin.Context, userID string) (any, error) {
		var req service.UpdateEpisodeAssetRequest
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.UpdateEpisodeAsset(userID, c.Param("id"), c.Param("episodeId"), c.Param("assetId"), req)
	}))
	r.DELETE("/dramas/:id/episodes/:episodeId/assets/:assetId", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return gin.H{"deleted": true}, svc.DeleteEpisodeAsset(userID, c.Param("id"), c.Param("episodeId"), c.Param("assetId"))
	}))
	r.POST("/dramas/:id/import-zip", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		data, valid := readUploadedZip(c)
		if !valid {
			return
		}
		result, err := svc.ImportProjectZip(user.ID, c.Param("id"), c.Query("target"), c.Query("role"), data)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})
	// 素材库直接导入 ZIP：不绑定作品，解压后的文件直接进用户资源库。
	r.POST("/resources/import-zip", func(c *gin.Context) {
		user, err := currentUser(c, svc)
		if err != nil {
			failService(c, err)
			return
		}
		data, valid := readUploadedZip(c)
		if !valid {
			return
		}
		result, err := svc.ImportLibraryZip(user.ID, data)
		if err != nil {
			failService(c, err)
			return
		}
		ok(c, result)
	})
	r.GET("/knowledge/genres", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.KnowledgeGenres(userID)
	}))
	r.POST("/knowledge/genres", dramaRoute(svc, 64<<10, func(c *gin.Context, userID string) (any, error) {
		var req service.KnowledgeGenreInput
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.CreateKnowledgeGenre(userID, req)
	}))
	r.PATCH("/knowledge/genres/:genreId", dramaRoute(svc, 64<<10, func(c *gin.Context, userID string) (any, error) {
		var req service.KnowledgeGenreInput
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.UpdateKnowledgeGenre(userID, c.Param("genreId"), req)
	}))
	r.DELETE("/knowledge/genres/:genreId", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return gin.H{"deleted": true}, svc.DeleteKnowledgeGenre(userID, c.Param("genreId"))
	}))
	r.POST("/dramas/:id/import-script", dramaRoute(svc, 8<<20, func(c *gin.Context, userID string) (any, error) {
		var req service.ImportKnowledgeScriptRequest
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.ImportKnowledgeScript(userID, c.Param("id"), req)
	}))
	r.GET("/knowledge/compliance/rules", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.KnowledgeComplianceRules(userID)
	}))
	r.POST("/knowledge/compliance/rules", dramaRoute(svc, 64<<10, func(c *gin.Context, userID string) (any, error) {
		var req service.KnowledgeComplianceRuleInput
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.CreateKnowledgeComplianceRule(userID, req)
	}))
	r.PATCH("/knowledge/compliance/rules/:ruleId", dramaRoute(svc, 64<<10, func(c *gin.Context, userID string) (any, error) {
		var req service.KnowledgeComplianceRuleInput
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.UpdateKnowledgeComplianceRule(userID, c.Param("ruleId"), req)
	}))
	r.DELETE("/knowledge/compliance/rules/:ruleId", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return gin.H{"deleted": true}, svc.DeleteKnowledgeComplianceRule(userID, c.Param("ruleId"))
	}))
	r.POST("/dramas/:id/episodes/:episodeId/compliance/check", dramaRoute(svc, 16<<10, func(c *gin.Context, userID string) (any, error) {
		var req struct {
			Scope string `json:"scope"`
		}
		if c.Request.ContentLength > 0 {
			if err := bindDramaJSON(c, &req); err != nil {
				return nil, err
			}
		}
		if req.Scope == "" {
			req.Scope = c.Query("scope")
		}
		return svc.CheckEpisodeCompliance(userID, c.Param("id"), c.Param("episodeId"), req.Scope)
	}))
	r.GET("/dramas/:id/episodes/:episodeId/compliance", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.EpisodeCompliance(userID, c.Param("id"), c.Param("episodeId"))
	}))
	r.GET("/dramas/:id/episodes/:episodeId/narration", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.EpisodeNarration(userID, c.Param("id"), c.Param("episodeId"))
	}))
	r.POST("/dramas/:id/episodes/:episodeId/narration/generate", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.GenerateEpisodeNarration(userID, c.Param("id"), c.Param("episodeId"))
	}))
	r.PUT("/dramas/:id/episodes/:episodeId/narration", dramaRoute(svc, 256<<10, func(c *gin.Context, userID string) (any, error) {
		var req struct {
			Text string `json:"text"`
		}
		if err := bindDramaJSON(c, &req); err != nil {
			return nil, err
		}
		return svc.SaveEpisodeNarration(userID, c.Param("id"), c.Param("episodeId"), req.Text)
	}))
	r.GET("/dramas/:id/episodes/:episodeId/subtitles", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.EpisodeSubtitles(userID, c.Param("id"), c.Param("episodeId"))
	}))
	r.POST("/dramas/:id/episodes/:episodeId/subtitles/generate", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		return svc.GenerateEpisodeSubtitles(userID, c.Param("id"), c.Param("episodeId"))
	}))
	r.GET("/resources/:id/document-text", dramaRoute(svc, 0, func(c *gin.Context, userID string) (any, error) {
		text, err := svc.ResourceDocumentText(userID, c.Param("id"))
		if err != nil {
			return nil, err
		}
		return gin.H{"text": text}, nil
	}))
}
