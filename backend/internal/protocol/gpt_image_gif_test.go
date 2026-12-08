package protocol

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestGPTImage26GIFPlugins(t *testing.T) {
	for _, tc := range []struct {
		pkg, provider string
	}{
		{"a6api.yingce-plugin", "a6api-image"},
		{"openai-images.yingce-plugin", "openai-image"},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			a := officialPackageAdapter(t, tc.pkg, tc.provider)
			ctx := context.Background()
			req := GenerationRequest{
				Capability: CapabilityImage,
				Model:      "gpt-image-2.6-flare",
				Prompt:     "looping animation",
				ImageParameters: map[string]any{
					"outputFormat":    "gif",
					"frameCount":      9,
					"frameDurationMs": 200,
				},
			}
			spec, err := a.BuildCreate(ctx, RequestContext{Request: req})
			if err != nil {
				t.Fatal(err)
			}
			body := manifestTestBody(t, spec)
			if body["output_format"] != "gif" || fmt.Sprint(body["frame_count"]) != "9" || fmt.Sprint(body["frame_duration_ms"]) != "200" {
				t.Fatalf("GIF request = %#v", body)
			}
			req.ImageParameters["outputFormat"] = "png"
			spec, err = a.BuildCreate(ctx, RequestContext{Request: req})
			if err != nil {
				t.Fatal(err)
			}
			body = manifestTestBody(t, spec)
			if body["output_format"] != "png" || body["frame_count"] != nil || body["frame_duration_ms"] != nil {
				t.Fatalf("static request leaked GIF fields: %#v", body)
			}
			req.ImageParameters["outputFormat"] = "gif"
			req.ImageParameters["frameCount"] = 17
			if _, err := a.BuildCreate(ctx, RequestContext{Request: req}); err == nil {
				t.Fatal("invalid GIF frame count accepted")
			}
			req.ImageParameters["frameCount"] = 9
			req.Images = []MediaReference{{URL: "https://example.com/mask.png", Role: "mask"}}
			if _, err := a.BuildCreate(ctx, RequestContext{Request: req}); err == nil {
				t.Fatal("GIF with mask accepted")
			}
			for _, tt := range []struct {
				payload, prefix string
			}{
				{`{"data":[{"b64_json":"R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"}]}`, "data:image/gif;base64,"},
				{`{"output_format":"png","data":[{"b64_json":"R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"}]}`, "data:image/gif;base64,"},
				{`{"output_format":"webp","data":[{"b64_json":"UklGRiIAAABXRUJQVlA4IA=="}]}`, "data:image/webp;base64,"},
			} {
				got, err := a.ParseCreate(ctx, []byte(tt.payload))
				if err != nil || got.Result == nil || len(got.Result.Images) != 1 || !strings.HasPrefix(got.Result.Images[0].DataURL, tt.prefix) {
					t.Fatalf("response = %#v, error = %v, want prefix %s", got, err, tt.prefix)
				}
			}
			got, err := a.ParseCreate(ctx, []byte(`{"data":[{"url":"https://example.com/animation.gif"}]}`))
			if err != nil || got.Result == nil || len(got.Result.Images) != 1 || got.Result.Images[0].URL != "https://example.com/animation.gif" {
				t.Fatalf("URL response = %#v, error = %v", got, err)
			}
		})
	}
}
