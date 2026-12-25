package app

import (
	"bytes"
	"strings"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/production"
)

func TestEpisodeReferenceAssetsLockStyleInSegmentPrompt(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	imageResource, err := svc.UploadResourceFile("usr-drama", "风格参考.png", 4, "image", 512, 512, 0, bytes.NewReader([]byte("\x89PNG\r\n\x1a\n")), "ref-image-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateEpisodeAsset("usr-drama", project, episodeID, CreateEpisodeAssetRequest{ResourceID: imageResource.ID, Role: model.EpisodeAssetRoleReference, Name: "国风参考图"}); err != nil {
		t.Fatal(err)
	}
	shots := []model.DramaShot{{ID: "shot-1", ProjectID: project, EpisodeID: episodeID, Position: 0, SegmentIndex: 0, Action: "画面", DurationMs: 3000}}
	drafts := svc.buildDramaSegmentDrafts(DramaSettings{}, dramaBibleMeta{}, shots, nil, nil)
	if len(drafts) != 1 {
		t.Fatalf("drafts = %d", len(drafts))
	}
	if !drafts[0].input.StyleLockedReference {
		t.Fatal("style locked reference flag should be set")
	}
	if len(drafts[0].view.Request.References) != 1 || drafts[0].view.Request.References[0].ResourceID != imageResource.ID {
		t.Fatalf("references = %+v", drafts[0].view.Request.References)
	}
	prompt := production.SegmentVideoPrompt(drafts[0].input)
	if !strings.Contains(prompt, "【锁风格】") || !strings.Contains(prompt, "画风以参考图为准") {
		t.Fatalf("prompt missing style lock declaration: %s", prompt)
	}
}

func TestEpisodeReferenceAssetsFallbackWhenInvalid(t *testing.T) {
	svc, project, episodeID := newZipImportTestService(t)
	// 非图片资源绑定为参考图：应被忽略并回退为仅提示词风格。
	videoResource, err := svc.UploadResourceFile("usr-drama", "clip.webm", 4, "video", 0, 0, 0, bytes.NewReader([]byte("\x1aE\xdf\xa3")), "ref-video-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateEpisodeAsset("usr-drama", project, episodeID, CreateEpisodeAssetRequest{ResourceID: videoResource.ID, Role: model.EpisodeAssetRoleReference}); err != nil {
		t.Fatal(err)
	}
	shots := []model.DramaShot{{ID: "shot-1", ProjectID: project, EpisodeID: episodeID, Position: 0, SegmentIndex: 0, Action: "画面", DurationMs: 3000}}
	drafts := svc.buildDramaSegmentDrafts(DramaSettings{Settings: production.Settings{StylePrompt: "水墨风格"}}, dramaBibleMeta{}, shots, nil, nil)
	if len(drafts) != 1 {
		t.Fatalf("drafts = %d", len(drafts))
	}
	if drafts[0].input.StyleLockedReference {
		t.Fatal("non-image reference must not lock style")
	}
	if len(drafts[0].view.Request.References) != 0 {
		t.Fatalf("non-image reference must not be injected: %+v", drafts[0].view.Request.References)
	}
	prompt := production.SegmentVideoPrompt(drafts[0].input)
	if strings.Contains(prompt, "【锁风格】") {
		t.Fatalf("prompt should fallback to prompt-only style: %s", prompt)
	}
}
