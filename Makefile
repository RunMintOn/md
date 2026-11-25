.PHONY: all test app dogfood
all: app

APP := dist/md.app
CONTENTS := $(APP)/Contents
ICONSET := .build/AppIcon.iconset
DOCK_ICON := $(ICONSET)/icon_128x128@2x.png

node_modules/.package-lock.json: package-lock.json
	npm ci

.build/renderers: renderer/pele.js renderer/math.js node_modules/.package-lock.json
	npm run build
	mkdir -p .build
	touch $@

.build/editor.mod: scripts/prepare-mygo.py scripts/mygo_views.py scripts/mygo-syntax-masks.go.txt go.mod go.sum
	python3 -B scripts/prepare-mygo.py

test: .build/renderers .build/editor.mod
	go test -modfile=.build/editor.mod ./...

dogfood: .build/renderers .build/editor.mod
	go build -modfile=.build/editor.mod -tags dogfood -o .build/md-dogfood .
	.build/md-dogfood --dogfood "$$(mktemp -d "$(CURDIR)/.build/dogfood.XXXXXX")"

$(DOCK_ICON): assets/01_hash_cursor.svg scripts/build-icon.swift
	mkdir -p '$(ICONSET)'
	swift scripts/build-icon.swift $< '$(ICONSET)'

.build/AppIcon.icns: $(DOCK_ICON)
	iconutil -c icns '$(ICONSET)' -o $@

app: .build/renderers .build/editor.mod .build/AppIcon.icns
	mkdir -p '$(CONTENTS)/MacOS' '$(CONTENTS)/Resources/Notices'
	cp Info.plist '$(CONTENTS)/Info.plist'
	cp .build/AppIcon.icns '$(CONTENTS)/Resources/MarkdownEditor.icns'
	cp '$(DOCK_ICON)' '$(CONTENTS)/Resources/DockIcon.png'
	cp node_modules/pele/LICENSE '$(CONTENTS)/Resources/Notices/Pele.txt'
	cp node_modules/mathjax-full/LICENSE '$(CONTENTS)/Resources/Notices/MathJax.txt'
	cp .build/mygo/LICENSE '$(CONTENTS)/Resources/Notices/MyGo.txt'
	go build -modfile=.build/editor.mod -trimpath -ldflags="-s -w" -o '$(CONTENTS)/MacOS/md' .
	codesign --force --sign - '$(APP)'
