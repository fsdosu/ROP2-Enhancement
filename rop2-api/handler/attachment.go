package handler

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"rop2-api/model"
	"rop2-api/utils"
)

const maxFileBytes = 10 << 20
const unsupportedFile = "不支持该文件格式，网页或大文件请改用链接提交"

func InitAttachments(router *gin.RouterGroup) {
	router.POST("/applicant/attachment", RequireLoginWithRefresh(true), uploadAttachment)
	router.GET("/result/attachment", RequireAdminWithRefresh(true), downloadAttachment)
}

func supportedName(name string) bool {
	if !utf8.ValidString(name) || len(name) > 255 || strings.ContainsAny(name, "/\\:") || strings.IndexFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
		return false
	}
	ext := filepath.Ext(name)
	if strings.TrimSpace(strings.TrimSuffix(name, ext)) == "" {
		return false
	}
	switch strings.ToLower(ext) {
	case ".pdf", ".png", ".jpg", ".jpeg", ".webp", ".doc", ".docx", ".ppt", ".pptx", ".zip":
		return true
	}
	return false
}

func uploadAttachment(ctx *gin.Context) {
	var arg struct {
		Form     uint32 `form:"formId" binding:"required"`
		Question uint32 `form:"questionId" binding:"required"`
	}
	if ctx.ShouldBindQuery(&arg) != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}
	form := model.ApplicantGetFormDetail(arg.Form)
	if form == nil || !model.HasAttachmentQuestion(form, arg.Question) {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	if problem := isFormOpen(form); problem != "" {
		ctx.AbortWithStatusJSON(utils.Message(problem, 400, 10))
		return
	}

	// 为 multipart 边界和文件名预留空间，单独限制文件本身的字节数。
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxFileBytes+(64<<10))
	err := ctx.Request.ParseMultipartForm(maxFileBytes)
	var overflow *http.MaxBytesError
	if errors.As(err, &overflow) {
		ctx.AbortWithStatusJSON(utils.Message("文件不能超过 10MB", 413, 1))
		return
	}
	if err != nil {
		ctx.AbortWithStatusJSON(utils.MessageBindFail())
		return
	}
	files := ctx.Request.MultipartForm.File
	if len(files) != 1 || len(files["file"]) != 1 {
		ctx.AbortWithStatusJSON(utils.Message("每道题只能上传一个附件", 400, 51))
		return
	}
	header := files["file"][0]
	if header.Size > maxFileBytes {
		ctx.AbortWithStatusJSON(utils.Message("文件不能超过 10MB", 413, 1))
		return
	}
	if !supportedName(header.Filename) {
		ctx.AbortWithStatusJSON(utils.Message(unsupportedFile, 400, 52))
		return
	}
	if header.Size == 0 {
		ctx.AbortWithStatusJSON(utils.Message("不能上传空文件", 400, 53))
		return
	}
	src, err := header.Open()
	if err != nil {
		ctx.AbortWithStatusJSON(utils.MessageInternalError())
		return
	}
	defer src.Close()
	var prefix [512]byte
	n, err := src.ReadAt(prefix[:], 0)
	if err != nil && err != io.EOF {
		ctx.AbortWithStatusJSON(utils.MessageInternalError())
		return
	}
	if strings.HasPrefix(http.DetectContentType(prefix[:n]), "text/html") {
		ctx.AbortWithStatusJSON(utils.Message(unsupportedFile, 400, 52))
		return
	}

	user := ctx.MustGet("identity").(userIdentity).getId()
	file := model.Attachment{Form: arg.Form, Question: arg.Question, ZjuId: user, Name: header.Filename}
	if err := storeAttachment(&file, src, header.Size); err != nil {
		ctx.AbortWithStatusJSON(utils.MessageInternalError())
		return
	}
	ctx.PureJSON(http.StatusOK, file)
}

func storeAttachment(file *model.Attachment, src io.Reader, size int64) error {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	file.Id = fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	path, err := model.AttachmentPath(file.Id)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(model.UploadDir, 0700); err != nil {
		return err
	}
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.CopyN(dst, src, size)
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = model.SaveAttachmentDraft(*file)
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

func downloadAttachment(ctx *gin.Context) {
	id := ctx.Query("id")
	path, err := model.AttachmentPath(id)
	if err != nil {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	admin := ctx.MustGet("identity").(AdminIdentity)
	file, err := model.GetSubmittedAttachment(admin.At, id)
	if err != nil || !supportedName(file.Name) {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	stat, err := os.Lstat(path)
	if err != nil || !stat.Mode().IsRegular() {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	src, err := os.Open(path)
	if err != nil {
		ctx.AbortWithStatusJSON(utils.MessageNotFound())
		return
	}
	defer src.Close()
	ctx.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
	ctx.Header("X-Content-Type-Options", "nosniff")
	ctx.Header("Cache-Control", "private, no-store")
	ctx.DataFromReader(http.StatusOK, stat.Size(), "application/octet-stream", src, nil)
}
