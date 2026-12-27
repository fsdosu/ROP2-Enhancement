package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAttachmentNames(t *testing.T) {
	for _, ext := range []string{"pdf", "PNG", "jpg", "JpEg", "webp", "doc", "docx", "ppt", "pptx", "zip"} {
		if !supportedName("实习作品 1." + ext) {
			t.Errorf("rejected extension %s", ext)
		}
	}
	for _, name := range []string{"", ".pdf", "x.png.exe", "x.svg", "x.htm", "x.docm", "x.mp4", "../x.jpg", "x\\x.png", "x\r\n.png", "x\u202e.pdf"} {
		if supportedName(name) {
			t.Errorf("accepted unsafe name %q", name)
		}
	}
}

func TestAnonymousAttachmentDownload(t *testing.T) {
	router := gin.New()
	InitAttachments(&router.RouterGroup)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/result/attachment", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous download returned %d", response.Code)
	}
}
