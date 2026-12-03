/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 *
 * author: Andrea Leardini <andrea.leardini@nethesis.it>
 */

package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nethesis/my/sync/internal/config"
)

func TestBuildSignInExperienceConfigBackgrounds(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	write("default.css", `.light { background-image: url("{{.BackgroundImage}}"); }
.dark { background-image: url("{{.BackgroundImageDark}}"); }`)
	write("light.svg", `<svg id="light"/>`)
	write("dark.svg", `<svg id="dark"/>`)

	engine := NewEngine(nil, &Options{ConfigFile: filepath.Join(dir, "config.yml")})

	t.Run("each placeholder gets the background of its theme", func(t *testing.T) {
		built, err := engine.buildSignInExperienceConfig(&config.SignInExperience{
			Branding: &config.SignInBranding{
				BackgroundPath:     "light.svg",
				BackgroundDarkPath: "dark.svg",
			},
			CustomCSSPath: "default.css",
		}, dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		css := built.CustomCSS
		if strings.Contains(css, "{{.") {
			t.Fatalf("placeholders left in the CSS: %s", css)
		}
		lightURL, _ := engine.loadFileAsDataURL(filepath.Join(dir, "light.svg"))
		darkURL, _ := engine.loadFileAsDataURL(filepath.Join(dir, "dark.svg"))
		if !strings.Contains(css, `.light { background-image: url("`+lightURL+`"); }`) {
			t.Errorf("light background not substituted: %s", css)
		}
		if !strings.Contains(css, `.dark { background-image: url("`+darkURL+`"); }`) {
			t.Errorf("dark background not substituted: %s", css)
		}
	})

	t.Run("without a dark background its placeholder stays", func(t *testing.T) {
		built, err := engine.buildSignInExperienceConfig(&config.SignInExperience{
			Branding:      &config.SignInBranding{BackgroundPath: "light.svg"},
			CustomCSSPath: "default.css",
		}, dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if strings.Contains(built.CustomCSS, "{{.BackgroundImage}}") {
			t.Errorf("light placeholder not substituted: %s", built.CustomCSS)
		}
		if !strings.Contains(built.CustomCSS, "{{.BackgroundImageDark}}") {
			t.Errorf("dark placeholder should stay without a dark background: %s", built.CustomCSS)
		}
	})
}
