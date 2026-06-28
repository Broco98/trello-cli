# GoReleaser 크로스플랫폼 배포 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `trello` 단일 바이너리를 GoReleaser로 macOS/Linux/Windows에 배포하고, `tl` 짧은 별칭을 각 플랫폼 표준 방식(symlink / Scoop shortcut)으로 제공한다.

**Architecture:** 중복 엔트리포인트 `cmd/tl`을 제거하고 `cmd/trello` 하나만 빌드한다. 로컬 빌드는 Makefile이 symlink로 `tl`을 만들고, 배포는 GoReleaser가 git 태그를 받아 크로스컴파일 + GitHub Releases + Homebrew Cask(macOS/Linux) + Scoop bucket(Windows)을 자동 생성한다. 버전은 `-ldflags`로 `main.version`에 주입한다.

**Tech Stack:** Go 1.26, GoReleaser v2, GitHub Actions, Homebrew Cask, Scoop, Make

## Global Constraints

- Go module: `github.com/Broco98/trello-cli` — GitHub owner는 `Broco98`.
- 빌드 대상 바이너리는 `trello` 하나뿐. `cmd/tl`은 삭제한다 (`go install` 경로 포기, brew/scoop/symlink로 대체).
- 버전 주입 변수는 `main.version` (현재 `cmd/trello/main.go`의 `var version = "dev"`).
- 별칭 정책: macOS/Linux는 symlink(`tl` → `trello`), Windows는 Scoop `shortcuts`로 `tl` 제공. winget/raw zip 경로는 `trello`만 제공한다.
- CGO 비활성(`CGO_ENABLED=0`) — `go-keyring`는 순수 Go라 크로스컴파일 가능.
- 배포 타깃: `darwin/amd64`, `darwin/arm64`, `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64`.

---

## File Structure

생성/수정/삭제할 파일과 책임:

- **삭제** `cmd/tl/main.go` — `cmd/trello/main.go`와 100% 동일한 중복 엔트리포인트.
- **수정** `Makefile` — `tl`을 별도 빌드하던 것을 symlink 생성으로 변경.
- **수정** `.gitignore` — `/tl` 항목 의미 유지(루트 빌드 방지). 변경 불필요할 수 있음(Task에서 확인).
- **수정** `README.md` — `go install .../cmd/tl@latest` 안내 제거 → Homebrew/Scoop/릴리스 바이너리 설치 안내로 교체.
- **생성** `.goreleaser.yaml` — 빌드/아카이브/체크섬/Homebrew Cask/Scoop 배포 정의.
- **생성** `.github/workflows/release.yml` — 태그 푸시 시 GoReleaser 실행.
- **수동(저장소 외부)** GitHub에 `Broco98/homebrew-tap`, `Broco98/scoop-bucket` 저장소 생성 + 배포용 PAT 시크릿 등록.

---

## Task 1: cmd/tl 제거 및 Makefile symlink 전환

**Files:**
- Delete: `cmd/tl/main.go` (디렉토리째 제거)
- Modify: `Makefile`
- Verify: `.gitignore` (이미 `/tl` 포함, 변경 없을 수 있음)

**Interfaces:**
- Consumes: 없음
- Produces: `make build` → `dist/trello`(실 바이너리) + `dist/tl`(symlink). `make version` → 주입 버전 문자열.

- [ ] **Step 1: cmd/tl 참조가 코드에 없음을 확인**

Run: `grep -rn "cmd/tl" --include="*.go" . | grep -v "_test.go"`
Expected: 출력 없음 (Go 코드에서 cmd/tl을 import하는 곳 없음. README/docs 텍스트 참조는 Task 4에서 처리)

- [ ] **Step 2: cmd/tl 디렉토리 삭제**

```bash
git rm -r cmd/tl
```
Expected: `rm 'cmd/tl/main.go'`

- [ ] **Step 3: 전체 빌드가 여전히 통과하는지 확인**

Run: `go build ./... && go vet ./...`
Expected: 에러 없이 종료(코드 0). cmd/tl 삭제가 다른 패키지에 영향 없음.

- [ ] **Step 4: Makefile을 symlink 방식으로 수정**

`Makefile` 전체를 아래로 교체:

```makefile
# Version is derived from git tags, falling back to a short commit hash.
# Override on the command line: make build VERSION=1.2.3
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

.PHONY: build version

# Build the trello binary into dist/ with the version injected,
# then expose the short `tl` alias as a symlink next to it.
build:
	go build -ldflags "$(LDFLAGS)" -o dist/trello ./cmd/trello
	ln -sf trello dist/tl

# Print the version that would be injected.
version:
	@echo $(VERSION)
```

- [ ] **Step 5: make build 검증**

Run: `make build && ls -l dist/ && ./dist/trello --version && ./dist/tl --version`
Expected:
- `dist/tl -> trello` 형태의 symlink가 보임
- 두 명령 모두 `trello version <git-describe>` 동일 출력

- [ ] **Step 6: 버전 오버라이드 검증**

Run: `make build VERSION=9.9.9 && ./dist/tl --version`
Expected: `trello version 9.9.9`

- [ ] **Step 7: 커밋**

```bash
git add Makefile .gitignore
git commit -m "build: drop cmd/tl entrypoint, alias tl via symlink in Makefile"
```

---

## Task 2: .goreleaser.yaml 작성

**Files:**
- Create: `.goreleaser.yaml`

**Interfaces:**
- Consumes: Task 1의 단일 바이너리 구조(`cmd/trello`, `main.version`)
- Produces: `goreleaser check` 통과하는 설정. `goreleaser release --snapshot`이 `dist/`에 크로스플랫폼 아카이브 생성.

- [ ] **Step 1: GoReleaser 설치 확인**

Run: `goreleaser --version`
Expected: `GoReleaser` 버전 출력. 없으면 `brew install goreleaser` 안내 후 설치.

- [ ] **Step 2: .goreleaser.yaml 생성**

`.goreleaser.yaml`:

```yaml
version: 2

project_name: trello-cli

before:
  hooks:
    - go mod tidy

builds:
  - id: trello
    main: ./cmd/trello
    binary: trello
    env:
      - CGO_ENABLED=0
    goos:
      - darwin
      - linux
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w -X main.version={{ .Version }}

archives:
  - id: trello
    ids:
      - trello
    name_template: >-
      {{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}
    formats:
      - tar.gz
    format_overrides:
      - goos: windows
        formats:
          - zip

checksum:
  name_template: "checksums.txt"

snapshot:
  version_template: "{{ incpatch .Version }}-snapshot"

changelog:
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"
      - "^chore:"

# macOS / Linux: Homebrew Cask. `tl` 별칭은 post-install hook으로 symlink 생성.
homebrew_casks:
  - name: trello-cli
    binaries:
      - trello
    repository:
      owner: Broco98
      name: homebrew-tap
      branch: main
    homepage: "https://github.com/Broco98/trello-cli"
    description: "AI-agent-first CLI for Trello, modeled on gh"
    hooks:
      post:
        install: |
          if File.exist?("#{staged_path}/trello")
            FileUtils.ln_sf "#{staged_path}/trello", "#{staged_path}/tl"
          end

# Windows: Scoop bucket. `shortcuts`로 tl 별칭 제공.
scoops:
  - name: trello-cli
    repository:
      owner: Broco98
      name: scoop-bucket
      branch: main
    homepage: "https://github.com/Broco98/trello-cli"
    description: "AI-agent-first CLI for Trello, modeled on gh"
    license: MIT
    shortcuts:
      - ["trello.exe", "tl"]
```

- [ ] **Step 3: 설정 문법 검증**

Run: `goreleaser check`
Expected: `config is valid` (1 warning까지는 허용 — deprecation 경고 시 메시지대로 필드명 수정)

- [ ] **Step 4: 스냅샷 빌드로 크로스컴파일 시뮬레이션 (태그 불필요)**

Run: `goreleaser release --snapshot --clean`
Expected: `dist/`에 6개 플랫폼 아카이브 생성:
- `trello-cli_*_darwin_amd64.tar.gz`, `..._darwin_arm64.tar.gz`
- `..._linux_amd64.tar.gz`, `..._linux_arm64.tar.gz`
- `..._windows_amd64.zip`, `..._windows_arm64.zip`
- `checksums.txt`

- [ ] **Step 5: 빌드된 바이너리 버전 주입 확인**

Run: `tar -xzf dist/trello-cli_*_darwin_arm64.tar.gz -O trello > /tmp/trello-snap 2>/dev/null; ls dist/trello_darwin_arm64*/trello && dist/trello_darwin_arm64*/trello --version`
Expected: `trello version <...>-snapshot` (스냅샷 버전 문자열, `dev` 아님 → ldflags 주입 성공)

- [ ] **Step 6: 커밋**

```bash
git add .goreleaser.yaml
git commit -m "build: add GoReleaser config for cross-platform release"
```

---

## Task 3: GitHub Actions 릴리스 워크플로

**Files:**
- Create: `.github/workflows/release.yml`

**Interfaces:**
- Consumes: Task 2의 `.goreleaser.yaml`
- Produces: `v*` 태그 푸시 시 GoReleaser를 실행해 GitHub Release + tap/bucket 갱신.

- [ ] **Step 1: 워크플로 파일 생성**

`.github/workflows/release.yml`:

```yaml
name: release

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write

jobs:
  goreleaser:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.26"

      - name: Run GoReleaser
        uses: goreleaser/goreleaser-action@v6
        with:
          distribution: goreleaser
          version: "~> v2"
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
          # tap/bucket 저장소(Broco98/homebrew-tap, Broco98/scoop-bucket)에
          # push 하려면 repo 권한이 있는 PAT가 필요하다 (GITHUB_TOKEN은 현재 repo만 접근 가능).
          HOMEBREW_TAP_GITHUB_TOKEN: ${{ secrets.TAP_GITHUB_TOKEN }}
          SCOOP_BUCKET_GITHUB_TOKEN: ${{ secrets.TAP_GITHUB_TOKEN }}
```

- [ ] **Step 2: YAML 문법 확인**

Run: `python3 -c "import yaml,sys; yaml.safe_load(open('.github/workflows/release.yml')); print('valid yaml')"`
Expected: `valid yaml`

- [ ] **Step 3: 커밋**

```bash
git add .github/workflows/release.yml
git commit -m "ci: add GoReleaser release workflow on tag push"
```

> **수동 사전 작업(저장소 외부, 첫 릴리스 전 1회):**
> 1. GitHub에 빈 공개 저장소 `Broco98/homebrew-tap`, `Broco98/scoop-bucket` 생성.
> 2. `repo` 스코프 PAT 발급 → 이 저장소 Settings > Secrets에 `TAP_GITHUB_TOKEN`으로 등록.
> 이 단계가 없으면 릴리스의 brew/scoop 게시 스텝만 실패하고, GitHub Release 자체는 정상 생성된다.

---

## Task 4: README 설치 안내 갱신

**Files:**
- Modify: `README.md:32-50` (Install 섹션)

**Interfaces:**
- Consumes: Task 2/3의 배포 채널(Homebrew Cask, Scoop, GitHub Releases)
- Produces: `go install .../cmd/tl@latest` 참조가 사라지고 새 채널 안내가 들어간 README.

- [ ] **Step 1: 현재 Install 섹션 확인**

Run: `sed -n '25,55p' README.md`
Expected: `go install github.com/Broco98/trello-cli/cmd/tl@latest`를 포함한 기존 안내 확인.

- [ ] **Step 2: cmd/tl 설치 안내 블록 제거 + 새 채널 추가**

`README.md`의 아래 블록(35–42행 부근)을 제거:

```markdown
To also get the short `tl` command (identical to `trello` — same commands, same
flags, same behavior), install the second entrypoint:

```bash
go install github.com/Broco98/trello-cli/cmd/tl@latest
```

Anywhere this README writes `trello`, you can type `tl` instead.
```

그리고 Install 섹션에 아래를 추가:

```markdown
### Homebrew (macOS / Linux)

```bash
brew install Broco98/tap/trello-cli
```

This installs `trello` and a short `tl` alias (symlink). Anywhere this README
writes `trello`, you can type `tl` instead.

### Scoop (Windows)

```powershell
scoop bucket add trello-cli https://github.com/Broco98/scoop-bucket
scoop install trello-cli
```

This installs `trello.exe` and a `tl` shortcut.

### Pre-built binaries

Download the archive for your OS/arch from the
[Releases page](https://github.com/Broco98/trello-cli/releases) and put the
`trello` binary on your `PATH`. On macOS/Linux you can add your own alias:
`ln -s "$(command -v trello)" /usr/local/bin/tl`.
```

- [ ] **Step 3: cmd/tl 잔존 참조 확인**

Run: `grep -n "cmd/tl" README.md`
Expected: 출력 없음.

- [ ] **Step 4: 커밋**

```bash
git add README.md
git commit -m "docs: replace go install tl with brew/scoop/release install"
```

---

## Task 5: 통합 검증

**Files:** 없음 (검증 전용)

- [ ] **Step 1: 전체 빌드/테스트 통과**

Run: `go build ./... && go test ./... && go vet ./...`
Expected: 모두 통과(코드 0).

- [ ] **Step 2: GoReleaser 설정 재검증**

Run: `goreleaser check`
Expected: `config is valid`.

- [ ] **Step 3: 최종 스냅샷 릴리스 시뮬레이션**

Run: `goreleaser release --snapshot --clean`
Expected: 6개 아카이브 + `checksums.txt` 생성, 에러 없음.

- [ ] **Step 4: 로컬 별칭 동작 확인**

Run: `make build && ./dist/tl board --help | head -3`
Expected: `tl`이 `trello`와 동일하게 동작(보드 명령 help 출력).

- [ ] **Step 5: (선택) 첫 릴리스 태그**

> 수동 사전 작업(tap/bucket 저장소 + `TAP_GITHUB_TOKEN`)이 끝났을 때만 실행.

```bash
git tag v0.1.0
git push origin v0.1.0
```
Expected: GitHub Actions `release` 워크플로가 돌고, Releases 페이지에 v0.1.0 + 6개 바이너리 + checksums가 생성됨. tap/bucket 저장소에 formula/manifest 커밋됨.

---

## Self-Review

**1. Spec coverage**
- cmd/tl 삭제 → Task 1 ✅
- Makefile symlink 별칭 → Task 1 ✅
- 버전 주입 유지 → Task 1(Makefile), Task 2(GoReleaser ldflags) ✅
- 크로스플랫폼 빌드(3 OS × 2 arch) → Task 2 `builds` ✅
- macOS/Linux 별칭(symlink) → Task 2 `homebrew_casks` post-install hook ✅
- Windows 별칭 → Task 2 `scoops.shortcuts` ✅
- 자동 릴리스 → Task 3 GitHub Actions ✅
- README 정리 → Task 4 ✅
- 검증 → Task 5 ✅

**2. Placeholder scan:** 모든 코드/명령 블록에 실제 내용 포함. TBD/TODO 없음. ✅

**3. Type consistency:** 바이너리 이름 `trello` 일관(builds.binary, archives.ids, casks.binaries, scoops.shortcuts). 버전 변수 `main.version` 일관(Makefile LDFLAGS, GoReleaser ldflags). owner `Broco98` 일관. ✅

> **주의(검증 단계에서 확인):** GoReleaser v2의 `homebrew_casks` post-install hook 안 별칭 symlink 구문은 Homebrew Cask DSL에 의존한다. `goreleaser check`와 첫 스냅샷에서 생성되는 cask 파일을 열어 `tl` symlink 로직이 들어갔는지 직접 확인할 것. 안 되면 대안: Scoop처럼 cask에 별칭 기능이 약하므로, Homebrew는 별칭 없이 `trello`만 제공하고 사용자가 `ln -s`로 직접 `tl`을 만들도록 README 안내로 후퇴.
