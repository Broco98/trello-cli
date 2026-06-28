# trello-cli: `skill` command + `tl` short alias — Design

- **날짜**: 2026-06-28
- **상태**: 설계 승인됨 (구현 계획 대기)
- **선행**: [trello-cli MVP 설계](2026-06-28-trello-cli-design.md) — 이 문서는 MVP 위에 추가되는 기능이다.

## 1. 목표

1. trello-cli가 **AI용 Claude Code 스킬을 내장**하고, 한 명령으로 사용자의 Claude 스킬
   디렉터리에 설치할 수 있게 한다 (`trello skill install`).
2. `trello`가 길어서, `gh`처럼 짧은 **`tl`** 명령으로도 실행할 수 있게 한다.

스킬 콘텐츠 자체는 이미 `skills/trello-cli/`(SKILL.md + references/)에 작성되어 있다.
이 문서는 그것을 **배포·설치하는 수단**과 `tl` 별칭을 다룬다.

## 2. `tl` 짧은 명령

- `cmd/tl/main.go`를 추가한다. `cmd/trello/main.go`와 동일하게 `cli.NewRootCmd`를 호출하는
  얇은 진입점이다 (CLI 로직은 `internal/cli`에 한 번만 존재 — 중복 없음).
- 설치: `go install github.com/Broco98/trello-cli/cmd/tl@latest` → `tl` 바이너리.
  `trello`와 `tl`은 동일하게 동작한다.
- 도움말의 명령 이름은 `trello`로 표시되어도 무방하다(busybox식). 별칭임을 README에 명시한다.

## 3. 스킬 내장 (go:embed)

- 저장소 루트의 `skills/`를 스킬의 **단일 출처**로 유지한다(사람이 읽기 좋고, Claude 스킬
  레이아웃과 동일). 복제본을 만들지 않는다.
- 루트에 `embed.go`(작은 패키지)를 두고 `//go:embed all:skills`로 디렉터리를 바이너리에
  내장한다. `all:` 접두사로 `_`/`.`로 시작하는 파일도 포함한다.
- 노출: `var Skills embed.FS` (루트 패키지, import 경로 = 모듈 경로).
- `go:embed` 지시문은 대상 디렉터리와 같은 위치의 Go 파일에 있어야 하므로, `skills/`가 루트에
  있는 이상 `embed.go`도 루트에 둔다.

## 4. `trello skill` 명령

```
trello skill list                      # 내장 스킬 목록 (name + description)
trello skill install [name...]         # 스킬을 Claude 스킬 디렉터리에 설치
```

> **인증 불필요**: `skill` 명령은 임베드된 파일을 로컬에 복사할 뿐 Trello API를 호출하지
> 않는다. 따라서 `newContext()`(자격증명 해석)를 호출하지 **않으며**, 자격증명이 없어도
> 동작해야 한다.

### `skill list`
- 내장 FS의 각 스킬(`skills/<name>/SKILL.md`)에서 frontmatter의 `name`/`description`만 파싱.
- 기본: 표(NAME, DESCRIPTION). `--json`: 객체 배열. 데이터는 stdout.

### `skill install [name...]`
- **대상 위치**:
  - 기본: `~/.claude/skills/` (개인용 — 모든 프로젝트에서 사용 가능)
  - `--project`: `./.claude/skills/` (현재 디렉터리 기준)
  - `--dir <path>`: 임의 경로
  - 세 옵션은 상호배타. 둘 이상 지정 시 사용법 오류(exit 2).
- **선택**: 이름 인자 생략 시 내장된 **모든** 스킬 설치. 이름 지정 시 해당 스킬만.
  존재하지 않는 이름 → not-found(exit 4).
- **복사**: 임베드 FS의 `skills/<name>/` 하위 트리를 `<target>/<name>/...`로 구조 보존 복사.
- **덮어쓰기**: 대상 `<target>/<name>/`이 이미 있으면 기본은 에러(exit 1, 메시지로 `--force`
  안내). `--force` 지정 시 기존 디렉터리를 비우고 다시 설치.
- **출력**: 설치 경로 안내는 stderr. `--json`이면 설치된 스킬/경로 목록을 stdout에.

## 5. 내부 구조

```
embed.go                     # 루트: //go:embed all:skills → Skills embed.FS
cmd/tl/main.go               # tl 진입점 (trello와 동일 로직)
internal/skills/skills.go    # 임베드 FS 순회/복사, SKILL.md frontmatter(name/description) 파싱
internal/cli/skill.go        # skill list/install 커맨드 (얇게: 파싱+출력만)
```

### 책임 경계
- `internal/skills`는 CLI와 무관한 순수 로직: 스킬 열거, frontmatter 파싱, 대상 경로로 복사.
  `fs.FS`를 입력받아 테스트 시 임베드 FS 대신 가짜 FS/`t.TempDir()`을 쓸 수 있게 한다.
- `internal/cli/skill.go`는 플래그 파싱과 출력 렌더만 담당.

### 핵심 인터페이스 (구현 계획에서 확정)
- `type Skill struct { Name, Description string }`
- `skills.List(fsys fs.FS) ([]Skill, error)` — `skills/*/SKILL.md` frontmatter 파싱
- `skills.Install(fsys fs.FS, name, targetDir string, force bool) (installedPath string, error)`
- `skills.Root` — 설치 대상 기본값 계산(`~/.claude/skills`), `--project`/`--dir` 대응 헬퍼

## 6. 테스트 전략 (TDD)
- `internal/skills` (핵심):
  - `List`가 임베드 FS에서 name/description를 정확히 파싱.
  - `Install`이 `t.TempDir()` 대상에 파일 트리를 구조 보존 복사.
  - 대상 존재 시 에러, `--force`면 덮어쓰기.
  - 없는 이름 → not-found.
- `internal/cli`:
  - `skill list` 표/JSON 렌더.
  - `skill install --dir <tmp>` 통합(네트워크 불필요) — 파일이 실제로 생기는지.
- `cmd/tl`: 빌드 확인.

## 7. 종료 코드 (기존 표 재사용)
- 0 성공 / 1 일반 오류(덮어쓰기 충돌 등) / 2 사용법(상호배타 플래그 위반) / 4 not-found(없는 스킬).

## 8. 비범위 (YAGNI — README의 Roadmap에도 기록)
- `skill remove` / `skill upgrade` — 지금은 `--force` 재설치로 충분.
- 원격 스킬 레지스트리 / 서드파티 스킬 설치 — 내장 스킬만.
