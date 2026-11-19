.PHONY: all test app
all: app

node_modules/.package-lock.json: package-lock.json
	npm ci

.build/renderers: renderer/pele.js renderer/math.js node_modules/.package-lock.json
	npm run build
	mkdir -p .build
	touch $@

.build/editor.mod: scripts/prepare-mygo.py go.mod go.sum
	python3 scripts/prepare-mygo.py

test: .build/renderers .build/editor.mod
	go test -modfile=.build/editor.mod ./...

app: .build/renderers .build/editor.mod
	mkdir -p 'dist/Markdown Editor.app/Contents/MacOS'
	mkdir -p 'dist/Markdown Editor.app/Contents/Resources/Notices'
	cp Info.plist 'dist/Markdown Editor.app/Contents/Info.plist'
	cp node_modules/pele/LICENSE 'dist/Markdown Editor.app/Contents/Resources/Notices/Pele.txt'
	cp node_modules/mathjax-full/LICENSE 'dist/Markdown Editor.app/Contents/Resources/Notices/MathJax.txt'
	cp .build/mygo/LICENSE 'dist/Markdown Editor.app/Contents/Resources/Notices/MyGo.txt'
	go build -modfile=.build/editor.mod -trimpath -ldflags="-s -w" -o 'dist/Markdown Editor.app/Contents/MacOS/Markdown Editor' .
	codesign --force --sign - 'dist/Markdown Editor.app'
