# trello-cli 설계 문서

- **날짜**: 2026-06-28
- **상태**: 설계 승인됨 (구현 계획 대기)
- **저장소**: https://github.com/Broco98/trello-cli

## 1. 목표와 범위

### 목표
- GitHub의 `gh` CLI를 참고해, Trello를 명령줄에서 다루는 CLI를 만든다.
- **주 사용자는 AI 에이전트**(예: Claude), 사람은 보조 사용자다.
- 따라서 예측 가능한 인자, 안정적인 종료 코드, 스크립트 친화적 출력이 1순위다.

### 핵심 설계 결정 요약

| 항목 | 결정 |
|---|---|
| 언어/배포 | Go 단일 정적 바이너리 |
| 주 사용자 | AI 에이전트 (사람 보조) |
| 명령 구조 | `gh`식 명사-동사 서브커맨드 |
| 인증 | `trello auth login` + 환경변수 우선 폴백 |
| 출력 | 기본 사람용 표 / `--json`으로 기계용 |
| MVP 범위 | board·list·card CRUD + comment·label·due |
| CLI 프레임워크 | Cobra (gh와 동일, de-facto 표준) |
| HTTP | 표준 `net/http` (의존성 최소) |

### 비범위 (YAGNI — 1차 제외)
- checklist, member 할당, attachment, 전역 search
- 자연어 해석 래퍼 (`trello "오늘 할 일 만들어줘"` 같은 것)
- 위 항목들은 명령 체계가 확장 가능하도록 설계하되, MVP에는 넣지 않는다.

## 2. CLI 표면 (명령 체계)

`gh`의 `gh <noun> <verb> [flags]` 패턴을 따른다.

```
trello auth     login | logout | status
trello board    list | view <board> | set-default <board>
trello list     list --board <board>             # 보드의 리스트들 조회
trello card     list   [--board <b>] [--list <l>]
                view   <card>
                create --list <l> --name <name> [--desc] [--due] [--label]
                edit   <card> [--name] [--desc] [--due] [--list <l>]
                move   <card> --list <l>
                comment <card> --message <msg>
                label  <card> --add <label> | --remove <label>
                close  <card>                     # archive
```

### 어순과 동사 어휘 (검증된 규칙)
- **명사-동사 어순**: 리소스 중심 CLI 계열(gh·gcloud·az·docker·stripe)의 지배적 관습.
  보편 표준은 아니지만(git·npm·kubectl 등은 verb-first), `gh`를 모델로 한 이 도구에는 정답이다.
- **동사 어휘를 고정한다** (이름 표류 방지, clig.dev·MS .NET 권고):
  - `create` / `list` / `view` / `edit` / `delete` / `move`
  - `get`·`show`(→ `view`), `update`(→ `edit`), `rm`(→ `delete`), `ls`(→ `list`) 같은 동의어 금지.
- **도메인 동사**는 위 CRUD 어휘와 별개로 허용한다: `move`, `comment`, `label`, `close`, `set-default`, `login`.
  모두 `gh` 선례가 있다 (`gh issue close`, `gh pr merge`, `gh repo set-default`, `gh auth login`).
  여기서 `close`는 Trello의 archive(소프트 삭제)에 해당하며, 영구 삭제가 필요해지면 `delete`를 별도로 둔다.
- 모든 명사에 **동일한 동사 집합**을 일관되게 적용한다.

### 참조 해석 (reference resolution)
- board/list/card는 **ID로도, 이름으로도** 받는다.
- 이름이 모호하면 후보 목록을 **stderr**에 출력하고 **종료 코드 5**로 종료한다.
- 이 fuzzy 이름 해석은 `gh` 흉내가 아니다. `gh`는 정확한 `OWNER/REPO`만 받는다.
  Trello에는 `OWNER/REPO` 같은 안정적 사람용 슬러그가 없으므로, 그 부재를 메우기 위한 독자 기능으로 정당화된다.
- (선택적 강건성) 복수형 명사(`boards`, `cards`)를 단수형의 숨은 별칭으로 허용해, 에이전트가 잘못 추측해도 통하게 할 수 있다. 단수형이 정식·문서화 형태.

### 별칭 정책
- **별칭 없음**(에이전트 우선 → 단일 정식 표기가 가장 예측 가능).
- 임의 접두어 축약(kubectl/npm식)은 금지 — clig.dev가 함정으로 지목.

### `list list` 충돌에 대한 의도적 결정
명사 `list`(Trello List)와 동사 `list`가 만나 `trello list list --board X`가 된다.
사람 눈엔 어색하지만 **의도된 설계**다: 동사 일관성을 깨지 않고(모든 명사가 동일한 동사 집합),
Trello 공식 용어/API(`/lists`)와도 일치하며, 에이전트에겐 어색함이 무의미하고 예측 가능성만 이득이다.
나중에 이를 "버그"로 오인해 `board lists` 등으로 바꾸지 말 것.

## 3. 인증 & 설정

### 자격증명 해석 순서
Trello API는 **key + token 둘 다** 매 요청에 필요하다. 각각 아래 순서로 해석한다:

```
1. 명시 플래그 / stdin     (--api-key; 토큰은 stdin 또는 --token-file)
2. 환경변수                (TRELLO_API_KEY, TRELLO_TOKEN)  ← CI/에이전트 기본 경로
3. 저장된 로그인           (OS 키체인 1순위)
```

- `gh`의 `GH_TOKEN/GITHUB_TOKEN`은 "둘 중 하나" 우선쌍이라 구조가 다르다.
  Trello는 두 값을 모두 보내므로 그 비유를 그대로 적용하지 않는다.
- 환경변수가 저장된 로그인을 덮어쓰는 것은 표준 패턴이다 (gh·AWS·Stripe로 검증).

### 명령
- `trello auth login`: 대화형으로 key+token을 받아 **OS 키체인**에 저장.
  - 키체인 사용 불가 시 평문 설정파일로 폴백하되 **조용히 하지 않고 경고를 출력**한다 (`cli/cli#10108` 교훈).
- `trello auth status`: 현재 어느 소스(env/키체인/플래그)의 자격증명이 이겼는지, 어느 워크스페이스인지 출력.
- `trello auth logout`: 저장된 자격증명 삭제.

### 보안
- 토큰을 **플래그 값으로 받지 않는다** (ps 출력·셸 히스토리 유출). stdin 또는 `--token-file`만 허용.
- clig.dev는 환경변수 비밀값을 권장하지 않지만, AI/CI 환경에서는 실질적으로 필수이므로
  실용적으로 채택하되 문서에 그 트레이드오프를 명시한다.

### 설정 파일
- 위치: `~/.config/trello-cli/config.yml` (XDG Base Directory 준수, `$XDG_CONFIG_HOME` 우선).
- 저장 항목: 기본 보드(`board set-default`), 사용자 출력 취향 등.
- 기본 보드 설정 시 이후 명령에서 `--board` 생략 가능.

## 4. 출력 & 에러 계약 (AI 친화의 핵심)

### 스트림 계약
- `stdout` = **데이터만** (표 또는 JSON). 파이프 대상.
- `stderr` = 로그·진행·프롬프트·모호성 후보 목록·에러 메시지.
- 에이전트는 `stdout`만 안전하게 파싱하면 된다.

### 포맷
- 기본: 사람용 표. `--json`(불리언): 기계용 JSON으로 전환.
- **필드 선택은 `--fields <목록>`로 한다.** `--json`만 주고 `--fields`가 없으면 **전체 필드**를 출력한다.
  (`gh`는 `--json`에 필드 목록을 강제하지만, AI 우선 철학상 "전부 줘" 경로를 기본으로 한다. `--fields`는 선택적 projection.)
  구현 메모: 단일 옵션 `--json [필드]`는 Cobra에서 모호하므로 `--json`(bool) + `--fields`(string)로 실현한다.
- 내장 `--jq <expr>` 필터 제공 (jq 미설치여도 동작 — `gh`와 동일). `--json` 출력 경로 위에서 동작.
- **TTY 감지는 외형에만** 관여한다. **데이터 스키마는 절대 TTY로 바뀌지 않는다** (JSON vs 표 전환은 오직 `--json`으로만).
  - MVP의 관측 가능한 TTY 코스메틱은 **JSON pretty-print**다: 터미널이면 들여쓴 JSON, 파이프면 압축 JSON(`gh`와 동일).
  - ANSI **색상**은 MVP 이후로 둔다. 다만 `--no-color` 플래그와 `NO_COLOR` 규칙은 지금 정의·존중하며(색을 도입하면 즉시 적용), 색 비활성 조건은: `NO_COLOR`(비어있지 않게 설정) / `--no-color` / `TERM=dumb` / 비-TTY 중 하나라도 해당.

### 종료 코드 표
에이전트가 stderr 파싱 없이 분기할 수 있도록 안정적으로 정의한다.

| 코드 | 의미 |
|---|---|
| 0 | 성공 |
| 1 | 일반 실패 |
| 2 | 사용법 오류 (잘못된 플래그/인자) |
| 3 | 인증 실패 |
| 4 | 리소스 없음 (not found) |
| 5 | 참조 모호 (이름이 여러 후보) |

### 에러 출력
- 기본: 사람용 한 줄 메시지를 stderr에 출력.
- `--json` 모드: 에러도 `{"error":{"code":...,"message":...}}` 형태로 stderr에 JSON 출력 → 에이전트가 구조적으로 처리.

### 표준 위생 (POSIX/GNU)
- 모든 플래그에 롱폼 제공, `--help` / `--version` 지원, `--`로 옵션 종료 허용, 옵션은 피연산자보다 앞.

## 5. 내부 아키텍처 (Go 패키지 구조)

`gh`와 동일한 계층 분리. 각 단위는 단일 책임 + 독립 테스트 가능.

```
cmd/trello/                 main: 진입점만
internal/
  cli/        Cobra 루트 + 서브커맨드 등록 (auth/board/list/card)
  cli/<noun>/ 각 명사별 커맨드 (card_create.go 등) — 파싱·출력만, 로직 없음
  trello/     Trello REST API 클라이언트 (순수, CLI 무관) — 단위 테스트 핵심
  auth/       자격증명 해석 체인 + 키체인/설정 저장
  config/     XDG 설정 로드/저장, 기본 보드 컨텍스트
  resolve/    이름→ID 참조 해석 (모호성 → 후보 + 종료코드 5)
  output/     표/JSON 렌더러, TTY·NO_COLOR 감지, 스트림 계약
  ioutil/     stdin 토큰 읽기 등
```

### 라이브러리 선택
- **CLI 프레임워크: Cobra** (gh가 쓰는 de-facto 표준).
- **HTTP: 표준 `net/http`** (의존성 최소, 단일 바이너리 철학).
- **키체인**: OS별 시크릿 저장소 접근 라이브러리 (구현 계획에서 구체 라이브러리 선정).

### 책임 경계
- `cli/<noun>` 계층은 **얇게** 유지: 플래그 파싱과 출력 렌더링만 담당, 비즈니스 로직 없음.
- 로직의 핵심은 `internal/trello`(API 호출)와 `internal/resolve`(참조 해석)에 모은다.

## 6. 테스트 전략
- **단위 테스트 핵심**: `internal/trello`(API 클라이언트, `httptest`로 모킹), `internal/resolve`(참조 해석·모호성 분기).
- **출력 계약 테스트**: `internal/output`의 stdout/stderr 분리, JSON 스키마, TTY/NO_COLOR 분기.
- **통합 테스트**: 커맨드 계층이 얇으므로 소수의 종단 테스트로 명령→출력 흐름 검증.

## 7. 검증 근거
이 설계는 다음 권위 출처에 대조해 6개 차원(어순·구조·gh 사실성·기계 출력·인증·네이밍)으로 검증되었다:
clig.dev (Command Line Interface Guidelines), 12 Factor CLI Apps, POSIX.1-2017 Utility Conventions,
GNU Coding Standards, GitHub `gh` 공식 매뉴얼, Heroku CLI Style Guide, Microsoft .NET CLI 설계 가이드.
모든 인용 출처는 실제 페이지를 확인했으며, 핵심 결론은 적대적 재검증을 통과했다.
