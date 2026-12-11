# 변경 이력

사용자에게 영향을 주는 변경을 버전별로 기록합니다. 날짜는 `YYYY-MM-DD` 형식이며, `Unreleased`는 다음 릴리스 후보입니다.

## [Unreleased]

## [0.21.0] - 2026-12-11

- LORA-76: Tuivory Go v0.12.9의 메뉴 색상으로 배경 대비를 높이고, 괄호 단축문자를 메뉴명에 붙이고, 메뉴 팝업 이중선을 복원했습니다.
- LORA-76: Use Tuivory Go v0.12.9 for stronger menu background contrast, compact mnemonic labels, and double-line menu popups.

- LORA-76: 상단 메뉴는 좁은 창에서 간격을 줄이고, 들어가지 않는 항목은 오른쪽 `>`에서 엽니다.
- LORA-76: The menu bar reduces spacing on narrow terminals and opens items that do not fit from the rightmost `>`.

## [0.20.1] - 2026-11-16

- LORA-77: Tuivory Go v0.12.6을 적용했습니다. 객체 상세와 결과 탭은 한 줄로 표시하고, 공통 폼 팝업의 오른쪽 위 그림자 한 칸을 비웁니다.
- LORA-77: Adopt Tuivory Go v0.12.6. Object details and result tabs stay on one row, and shared form popups leave the top-right shadow cell clear.

- LORA-77: 스키마 객체 상세의 컬럼·데이터·DDL 탭을 마우스로 전환할 수 있도록 수정했습니다.
- LORA-77: Restore mouse switching between the Columns, Data, and DDL tabs in schema object details.

- LORA-77: 설정 팝업 하단의 문자 표시 안내를 여백이 있는 테두리 안으로 옮겼습니다.
- LORA-77: Inset and frame the character display note at the bottom of Settings.

- LORA-77: 접속 팝업에서 저장된 접속과 접속 정보 상자를 붙이고 버튼 밑의 여백을 줄였습니다.
- LORA-77: Bring the saved connections and connection details panels together and reduce space below the buttons.

- LORA-77: 메뉴를 닫으면 상단 메뉴의 선택 강조를 지웁니다.
- LORA-77: Clear the menu bar highlight when closing a menu.

- LORA-77: 결과 그리드 헤더 배경이 본문과 구분되도록 복원했습니다.
- LORA-77: Restore a distinct background for the result grid header.

- LORA-77: 원본 행에 작은 소수가 있을 때 그리드 커밋이 변경 충돌로 잘못 실패하는 문제를 수정했습니다.
- LORA-77: Fix false grid commit conflicts on rows containing small decimal values.

- LORA-77: 높이가 낮은 터미널에서 실행 메시지 목록과 DBMS_OUTPUT에 공간을 우선 배정하고, 보이지 않는 컨트롤은 Tab 이동에서 건너뜁니다. 폭이 좁으면 객체 상세 탭을 먼저 표시합니다.
- LORA-77: Prioritize the Messages statement list and DBMS_OUTPUT in short terminals, and skip invisible controls when tabbing. In narrow terminals, keep object details visible.

## [0.20.0] - 2026-11-13

- LORA-88: Oracle Free에서 검증한 PL/SQL 디버거를 추가합니다. 인자 없는 독립 프로시저에서 중단점, 단계 실행, 변수와 호출 스택 조회를 지원합니다.
- LORA-88: Add a PL/SQL debugger verified on Oracle Free, with breakpoints, stepping, scalar watches and call stacks for standalone parameterless procedures.

## [0.19.0] - 2026-11-12

- LORA-74: 조회 결과, 실행 메시지, DBMS_OUTPUT을 같은 작업 영역의 탭으로 전환합니다. 실행이 끝나도 편집기 포커스를 유지합니다.
- LORA-74: Switch between results, execution messages, and DBMS_OUTPUT in the same area. Finishing a run keeps editor focus.

## [0.18.0] - 2026-11-12

- LORA-86: 두 Oracle 접속의 테이블 데이터를 공통 키로 비교하여 한쪽에만 있는 행과 값이 달라진 컬럼을 조회합니다.
- LORA-86: Compare table data across two Oracle connections using shared keys, showing one-sided rows and changed columns.

## [0.17.0] - 2026-11-11

- LORA-84: ROWID가 검증된 단일 테이블 결과에서 행 추가·삭제 초안을 만들고, 기존 셀 수정과 함께 커밋하거나 롤백합니다.
- LORA-84: Stage row additions and deletions in verified single-table ROWID results, and commit or roll them back alongside cell edits.

## [0.16.0] - 2026-11-11

- LORA-85: Oracle 세션과 차단·대기 관계를 조회하고, 권한 및 대상 재확인 후 차단 세션 종료를 요청합니다.
- LORA-85: Browse Oracle sessions and blocking relationships, and terminate a blocker after rechecking permissions and identity.

## [0.15.0] - 2026-11-11

- LORA-87: 분할선 클릭 또는 단축키로 스키마·결과 창을 접고 이전 크기로 복원합니다.
- LORA-87: Click a divider or use a shortcut to collapse or restore the schema and results panes.

- LORA-83: SQL 한 문장을 실행하고 확인된 커서의 실제 계획과 단계별 실행 통계를 조회합니다.
- LORA-83: Execute one statement and view the verified cursor's actual plan and row-source statistics.

## [0.14.0] - 2026-11-11

- LORA-76: 공개 Tuivory Go 패키지를 v0.12.3으로 갱신합니다.
- LORA-76: Upgrade the public Tuivory Go package to v0.12.3.

- LORA-82: 두 Oracle 접속의 테이블과 컬럼 정의를 읽기 전용으로 비교합니다.
- LORA-82: Compare table and column definitions across two Oracle connections without changing either database.

- LORA-81: 스키마 데이터 탭에서 선택한 행의 외래 키를 따라 부모·자식 행을 읽기 전용으로 조회합니다.
- LORA-81: Follow foreign keys from a selected schema data row to read-only parent or child results.

- LORA-75: 스키마 브라우저 오른쪽에서 컬럼·데이터·DDL을 전환합니다. 데이터 미리보기는 기존 SQL 결과와 트랜잭션을 유지합니다.
- LORA-75: Switch between columns, data, and DDL beside the schema browser. Data previews preserve the existing SQL result and transaction.

## [0.13.0] - 2026-11-10

- LORA-80: 편집기와 F8 이력에서 SQL을 즐겨찾기에 저장하고 이름·태그로 검색해 새 탭에서 엽니다.
- LORA-80: Save SQL from the editor or F8 history, find favorites by name or tags, and open them in a new tab.

- LORA-73: 접속별 사용자 지정 환경 라벨을 저장하고 현재 접속과 위험 SQL·스크립트 실행 확인창에 표시합니다.
- LORA-73: Save a custom environment label per connection and show it on the active connection and risky SQL or script confirmations.

- Tuivory Go v0.12.2를 적용합니다. 팝업 버튼 가운데 정렬과 전용 그리드 헤더 배경색을 적용하고, 현재 셀과 선택 범위의 색상을 구분합니다.
- Adopt Tuivory Go v0.12.2 for centered popup buttons, a dedicated grid header background, and distinct colors for the current cell and selected range.

- LORA-50 그리드 수정값을 여러 행과 열에 임시 저장하고 명시적 커밋 때 일괄 반영합니다. 재실행 전 초안 폐기를 확인하며 실패한 일괄 변경은 되돌리고 초안을 보존합니다.
- LORA-50 Stage edits across rows and columns and write them as a batch on explicit commit. Confirm draft discard before rerunning and retain drafts after failed batches.

## [0.12.3] - 2026-11-06

### 개선 / Changed

- LORA-76: Tuivory Go v0.11.1을 적용하고 변경 행 번호의 `*`를 셀 변경색과 독립적으로 복원합니다. 공개 승인형 편집 세션과 실제 커서로 전환하고 자체 셀 입력 렌더러·커서 모양 필터를 제거합니다. Oracle 변경 확인·Alt+D·NULL·커밋/롤백은 유지합니다.
- LORA-76: Upgrade to Tuivory Go v0.11.1 and restore dirty-row gutter `*` independently from edited-cell colors. Use public host-approved edit sessions and real-cursor rendering, removing the local cell-input renderer/cursor-shape filter. Preserve Oracle review, Alt+D, NULL and transactions.

### 수정 / Fixed

- LORA-76: Enter·더블클릭을 같은 셀 내 편집 동작으로 통일합니다. 편집 불가 셀에서 상세창이 자동으로 열리지 않고 그리드에 사유를 안내합니다. Alt+D 별도 편집창과 문맥 메뉴의 셀 상세는 유지합니다.
- LORA-76: Enter/double-click share immediate in-cell editing. Unavailable cells remain in the grid with an explanation instead of automatically opening details. Keep the Alt+D editor and context-menu cell details.

## [0.12.2] - 2026-11-03

### 개선 / Changed

- LORA-76: Tuivory Go v0.10.2 루트 facade로 앱·테스트의 tview/tcell 직접 import를 제거하고, 팝업 표면 우회를 공개 SurfaceView로 교체합니다.
- LORA-76: Use the Tuivory Go v0.10.2 root facade instead of direct application/test tview/tcell imports and replace the popup surface workaround with public SurfaceView.
- LORA-76: 공개 Oracle SQL/PLSQL 분석기로 강조 전용 렉서·분류표를 교체합니다. 원문·색상·선택·키맵·자동완성 후보를 보존합니다. 기존 편집기 replace는 공통 편집기의 입력·대용량 표시 계약 검증에 따라 유지합니다.
- LORA-76: Replace the highlighting lexer/vocabulary with the public Oracle SQL/PLSQL analyzer, preserving literal text, colors, selection, keymaps and completion candidates. Retain the editor replacement pending shared-editor input/large-document compatibility.

- LORA-76: 상단 F10 메뉴 팝업이 실제 메뉴 라벨 아래에 열리도록 위치를 수정합니다. 한영 라벨·좁은 화면·크기 변경 시 공개 BarLayout/MenuPlacement로 좌표와 화면 경계를 맞춥니다.
- LORA-76: Anchor top F10 popups beneath their actual menu-bar labels using public BarLayout/MenuPlacement, preserving alignment and viewport bounds across languages and resizing.

- LORA-76: 공개 v0.10.0의 한글 보존·저색상 구문/분할선/비교표 대비·반응형 확인창을 적용해 40열의 취소 버튼 잘림을 해소합니다. 실제 앱 출력 회귀 검사를 추가합니다.
- LORA-76: Consume published v0.10.0 glyph preservation, low-color syntax/splitter/comparison contrast and responsive confirmations, resolving clipped Cancel buttons at 40 columns; add rendered-application regression coverage.

- LORA-76: 공개 Tuivory v0.10.2로 팝업 그림자를 오른쪽 1칸·아래 반 줄로 표시합니다. ASCII는 점으로 대체하고 배치·입력 경계를 유지합니다.
- LORA-76: Use public Tuivory v0.10.2 popup shadows, one cell right and half a row down, with ASCII dots and preserved layout/input boundaries.

- LORA-76: Windows 파사드 빌드 결함이 수정된 공개 SDK를 사용합니다. 회수된 v0.10.1은 사용하지 않습니다.
- LORA-76: Consume the public SDK fixing Windows facade compilation; do not use withdrawn v0.10.1.

## [0.12.1] - 2026-10-31

### 개선 / Changed

- LORA-76: Tuivory Go v0.5.0의 ShadowView/DimRegion으로 팝업 카드·그림자 직접 그리기를 제거하고 소스 편집 명령 목록을 공통 메뉴로 전환합니다. 기존 크기/입력·편집·암호 정책을 유지하며 원래 배경색을 Dim으로 감쇠합니다. Deprecated 소비를 정리하고 부족한 공통 API는 TVR-22~26에 요청했습니다.
- LORA-76: Adopt published Tuivory Go v0.5.0 ShadowView/DimRegion, remove local popup painting and migrate source-edit commands to the shared menu. Preserve sizing/input/edit/secret policies while dimming original backdrop colors. Retire deprecated consumers and request missing shared APIs in TVR-22–26.

## [0.12.0] - 2026-10-30

### 개선 / Changed

- LORA-76: 공통 PanelView의 메뉴 단일선을 사용해 별도 테두리 박스를 제거하고, 표면 기반 텍스트·비활성 회색/Dim·접두사 제거를 적용합니다. 상태 배경과 비활성 입력 차단을 유지합니다.
- LORA-76: Use common PanelView menu single borders, removing the separate border Box; adopt surface-aware text and gray/Dim disabled presentation without ordinary prefixes, preserving state backgrounds and disabled input exclusion.

- LORA-76: Tuivory Go v0.4.0 공개 메뉴·중첩 탐색·결과 Grid(data 프리셋)로 전환하고 독자 본체 그리기를 제거합니다. 기존 앱 키맵·원문 복사·ROWID 편집·트랜잭션 보호를 유지하며 헤더 구분선 드래그로 열 너비를 조절합니다. 현재 행 표식은 `>`, 공통 폭 생략 표식은 `~`이며 미커밋 셀 배경·상태줄 `*`를 사용합니다.
- LORA-76: Adopt published Tuivory Go v0.4.0 menus/nested navigation and Grid (data preset), removing local body rendering. Preserve global keymaps, original-value copying, ROWID editing and transaction guards; drag header dividers to resize columns. Current-row/clipping markers are `>`/`~`; edited cells retain distinct backgrounds and status `*`.

## [0.11.3] - 2026-10-29

### 개선 / Changed

- LORA-76: 스키마 트리의 컬럼 아이콘을 생략해 중복 말단 표식(· · / . C)을 하나로 줄이고 이름·자료형 공간을 두 칸 확보합니다.
- LORA-76: Omit redundant schema-column icons, keeping one leaf marker instead of · · / . C and recovering two cells for names/types.

### 문서 / Documentation

- LORA-76: Tuivory의 재사용 컴포넌트와 LazyOra의 화면 조합·배치·기능 연결 책임을 구분하고 한영 규칙·적용 기록을 정정합니다. 단일 공통 그리드의 옵션/프리셋 요청(TVR-17)은 유지합니다.
- LORA-76: Clarify reusable Tuivory controls versus LazyOra screen composition/layout/action binding in bilingual policies and integration records. Retain TVR-17's options/presets request on one shared grid.

## [0.11.2] - 2026-10-29

### 개선 / Changed

- LORA-76: Tuivory Go v0.2.0으로 갱신하고 공통 팝업의 한글 경계 보호와 제한 폭 라벨 처리를 공개 API에 위임합니다. 중복 `popupFill`을 제거하고 새 문자 쓰기 API에서도 ASCII 표시와 원문 보존을 유지합니다. 좁은 라벨의 생략 표식은 `~`입니다.
- LORA-76: Upgrade to Tuivory Go v0.2.0; delegate popup wide-glyph protection and clipped labels to public APIs. Remove duplicate `popupFill`, preserving ASCII rendering/original data with the new writing methods. Clipped labels use `~`.

## [0.11.1] - 2026-10-28

### 수정 / Fixed

- LORA-79: 한글·CJK·이모지 등 두 칸 문자가 공통 팝업 카드·그림자 경계에 걸리면 남은 반 칸 때문에 테두리 선이 사라지는 문제를 수정합니다. 접속·설정·앱 정보 등 공통 팝업에 적용하며 SQL·결과 원문은 유지합니다.
- LORA-79: Fix missing modal borders when a wide Korean/CJK/emoji glyph crosses a popup card or shadow boundary. Applies to shared dialogs including connection, settings and About, preserving original SQL/result data.

## [0.11.0] - 2026-10-28

### 추가 / Added

- LORA-78: 설정에서 자동/Unicode/ASCII 문자 표시를 저장하고 `--display-mode`로 이번 실행만 지정합니다. 출력 문자 지원 추정에 따라 ASCII/영어 UI로 대체하며 SQL·DB 값·복사/내보내기 원문과 언어 선호를 보존합니다.
- LORA-78: Add saved Auto/Unicode/ASCII display modes and a one-run `--display-mode` override. Fall back to ASCII/English UI using output capability estimates while preserving original SQL/data/copy/export and language preferences.

- LORA-72: Tuivory Go v0.1.0 공개 트리로 스키마 목록을 표시하고, 테이블·뷰 펼침 시 컬럼·자료형을 지연 조회합니다. 기존 사용자·유형 선택·검색·상세 보기를 유지하며 방향키/Space 펼침, Alt+방향키 가로 이동을 지원합니다.
- LORA-72: Use the public Tuivory Go v0.1.0 tree with lazy table/view columns and types. Preserve selectors, filtering and details; add arrow/Space expansion and Alt+arrow horizontal panning.

### 문서 / Documentation

- LORA-71: 한국어·영어 README와 사용·개발·Tuivory UI·호환성·Oracle 시험 안내를 현행화하고 문서 색인을 추가했습니다. F5 DBMS_OUTPUT 지원과 접속별 트랜잭션 설명을 바로잡고 보관 설계/검증 기록을 구분했습니다.
- LORA-71: Refreshed Korean/English guides and added a documentation index. Corrected script-output and workspace-transaction guidance, documented Tuivory integration, and distinguished current instructions from dated design/verification records. Published v0.10.2 binaries remain unchanged.

## [0.10.2] - 2026-10-24

### 개선

- LORA-70: 공통 테마·색상 프로필·폼·선택·버튼·표·그리드·SQL 문법색을 Tuivory v0.0.1 공개 Go 패키지로 통합했습니다. 기존 화면과 Oracle 실행·Toad 키맵·입력·복사·미커밋 상태를 유지하면서 중복 스타일 구현을 정리했습니다.
- LORA-70: Tuivory 적용 기준·의존 버전·갱신 절차와 12가지 테마/색상 조합의 회귀 검증 근거를 문서화했습니다.

## [0.10.1] - 2026-10-23

### 수정

- LORA-69: 테마와 8/16/256색·True Color 프로필을 구분하고 공통 선택·버튼·폼·문법색을 정비했습니다. 검정 글자에 굵게 속성이 적용되어 대비가 낮아지는 조합을 줄였습니다.
- LORA-69: 마스터 암호·암호 관리 안내문과 흑백 복사창 제목이 배경과 같은 색이 되는 문제를 수정했습니다. 테마 왕복 시 색상 값을 치환하지 않고 의미별 스타일을 다시 적용해 탭·상세 표·팝업의 색상과 입력 상태·포커스를 유지합니다.
- LORA-69: 미커밋 셀의 행 번호에 `*`, 선택 셀 상태에 안내 문구를 표시해 색상 외에도 변경을 확인할 수 있게 했습니다.

## [0.10.0] - 2026-10-23

### 추가

- LORA-66: 실제 키 배정에서 생성하는 5종 편집기 키맵 비교표를 도움말 메뉴와 F1/Alt+K에서 엽니다.

- LORA-67: VS Code·IntelliJ IDEA 편집 키맵을 추가하고 기존 기본 키맵을 Toad로 표시합니다. Toad 기본 선택과 기존 설정 호환성을 유지합니다.

- LORA-65: 접속창에서 Alt+V/접속 테스트로 작업용 접속을 바꾸지 않고 접속 가능 여부를 확인합니다.

- LORA-64: 메뉴에 기능별 구분선과 긴 편집·보기 메뉴의 2단계 하위 메뉴를 추가합니다.

- LORA-62: 같은 프로세스의 접속 작업 공간에서 마스터 잠금 해제 상태를 재사용하고 명시적 잠금·종료 시 키를 정리합니다.

- LORA-61: 파일 없는 SQL 탭에 사용자 지정 이름을 붙일 수 있습니다.

- LORA-60: 스키마 객체명의 실시간 부분 일치 검색과 Alt+I 검색 이동을 추가합니다.

- LORA-59: 분할선 드래그와 Alt+F8 키보드 모드로 SQL·결과·스키마 패널 크기를 조절합니다.

### 수정

- LORA-20: Unix 터미널에서 불필요한 Win32 입력 모드 협상을 차단해 Ctrl+Q 확인 종료 후 키 해제 보고가 셸에 남는 문제를 방지합니다. CSI-u와 modifyOtherKeys는 유지합니다.
- LORA-21: 열린 콤보박스 경계에 걸친 뒤쪽 한글 글자를 지워 목록 첫 글자가 가려지는 문제를 수정했습니다.
- LORA-59: SQL·결과 하단에 Alt+F8 키보드 패널 크기 조절을 안내합니다.
- LORA-66: 말줄임된 셀의 전문을 하단 상세에 표시하며 Enter·Tab으로 이동해 작은 화면에서도 스크롤할 수 있습니다.

- LORA-66: 키맵 비교표 셀의 배경을 불투명하게 칠해 현재 키맵 이름이 어두운 배경에 묻히는 문제를 수정했습니다. 헤더·현재 키맵을 구분하고 테마 전환 후에도 대비를 유지합니다.

- LORA-50: 커밋·롤백 성공 후 현재 그리드를 원래 SQL·바인드로 자동 재조회합니다. 정렬·필터·열 너비를 유지하고 미커밋 표시를 제거하며, 트랜잭션 성공과 결과 재조회 실패를 구분해 안내합니다.

- LORA-50: 편집용으로 검증한 실제 ROWID를 그리드에서 숨기고 원본 행·컬럼 매핑을 유지합니다. Alt+D로 별도 셀 편집창을 열고 하단에 표시하며, 셀 변경 미리보기의 기본 버튼을 진행으로 변경했습니다.

- LORA-64: 편집·보기의 하위 메뉴 때문에 상위 메뉴를 좌우로 이동하지 못하는 문제를 수정했습니다. 최상위 ←→는 메뉴 이동, Enter는 하위 메뉴 진입이며, 하위 메뉴의 ←/Esc는 복귀하고 →는 다음 상위 메뉴로 이동합니다.

- LORA-63: 접속 작업 공간의 공통 안내 중복과 목록 클릭 시 즉시 전환·닫힘을 수정합니다. 한 번 클릭은 선택만 하고 전환 버튼 또는 Enter로 확정합니다.

### 문서

- LORA-41: README 상단에 외국인 독자를 위한 영어 요약을 추가하고 프로젝트 소개를 정리했습니다.

## [0.9.0] - 2026-10-23

### 추가

- 결과 셀 인라인 편집(Enter·더블클릭·문자 입력), 기존 별도 편집창 유지 및 미커밋 변경 셀 배경색 표시.

- 실제 ROWID와 원본 컬럼을 포함한 단일 테이블 F9 SELECT 결과의 셀 편집을 지원합니다. 컬럼 별칭·WHERE·정렬·바인드와 추가 페이지의 행 매핑을 유지하고 ROWID·미지원 타입은 읽기 전용으로 표시합니다. 기존 충돌 검사·변경 확인·수동 커밋/롤백을 사용합니다.

## [0.8.0] - 2026-10-22

### 추가

- 결과창 전체화면·복원에 F12를 추가했습니다. 기존 Shift+F2를 유지하며 MobaXterm에서 Shift+F2가 일반 F12로 전달되는 경우에도 사용할 수 있습니다.

- 환경설정에 흑백(Black / White) 테마를 추가했습니다. SQL·결과·버튼·입력·팝업은 무채색을 사용하고 선택 반전·굵기·이중선으로 구분합니다.
- 도움말 메뉴에 오프라인 한·영 사용 가이드, 버전별 변경 이력, 공개 환경 진단 보기·복사와 GitHub 문제 신고·기능 제안 양식을 추가했습니다. 앱 정보는 메뉴 마지막에 유지합니다.
- 접속별 Oracle 세션과 SQL 탭·결과·트랜잭션을 분리한 작업 공간을 추가했습니다. Alt+J 전환·새 접속·닫기, 접속 대상·환경 표시와 공간별 미저장/미커밋 보호를 제공합니다.
- Oracle 버전별 외부 시험 계정용 공통 회귀 검사와 실제 접속 단절·넓은 결과 보관·4종 내보내기 디스크 부족 회귀 검사를 추가했습니다. Windows/macOS CI에서도 모의 UI·내보내기 검사를 실행합니다.

### 수정

- Windows에서 새 SQL 파일을 다시 저장할 때 실제 파일 권한과 저장한 스냅샷의 차이로 외부 변경 확인이 잘못 표시되는 문제를 수정했습니다. 플랫폼 회귀 검사에 SQL 파일 저장도 포함합니다.

- 구형 터미널의 F13~F24 입력을 Shift+F1~F12로 처리해 이전 찾기·실행·문맥 메뉴 등 기존 수정 기능키의 호환성을 통일했습니다.
- Linux 콘솔 등에서 Shift+F2가 F14로 전달되어 결과창 전체화면이 동작하지 않는 문제를 수정했습니다. 일반 F2·수정 키 전송 방식과 Esc 복원은 유지합니다.
- F1 도움말·편집기 키맵·내장 한영 가이드의 최신 메뉴/키/터미널·테마 설명을 현행화했습니다. 단축키가 없는 기능은 메뉴 경로를 표시하고 전체 메뉴 명령의 도움말 포함 여부를 검사합니다.
- 풍부한 색상의 라이트 SQL·PL/SQL 편집기와 입력칸을 RGB 흰색으로 지정해 터미널 white 팔레트가 회색인 경우의 차이를 줄였습니다.
- Unix에서 TERM이 없거나 빈 값일 때 ansi를 기본 사용하도록 했습니다. 명시된 터미널 설정과 프로세스 환경, Windows 콘솔 선택은 유지합니다.
- 접속·About 등 중앙 팝업의 여백·버튼 사이에 배경 테두리가 비치는 문제를 수정했습니다. 8/16색 화면은 RGB 근사색 대신 중립 ANSI 배경과 고대비 강조를 사용하며, 환경 진단에 터미널 마우스 지원 여부를 표시합니다.
- F10을 상단 메뉴 열기·닫기로 배정하고, SQL·결과·스키마 문맥 메뉴와 PL/SQL 소스 편집 메뉴를 Shift+F10으로 변경했습니다. Alt+M·Alt+문자와 우클릭은 유지합니다.
- F2·Shift+F2 전체화면에서 Esc로 분할 화면을 복원합니다. 열린 팝업 닫기와 실행 중 쿼리 취소가 우선하며 SQL·결과·선택·스크롤 상태를 유지합니다.
- 상단 메뉴·우클릭 메뉴를 열 때 빈 공간이 SQL·결과 배경을 덮어 지우는 문제를 수정하고, 열린 메뉴가 터미널 크기 변경에 맞춰 배치되도록 했습니다.
- 화면 전반의 본문·안내문·목록·컨테이너·폼 버튼·체크박스 스타일을 공통화했습니다. 초기 화면과 테마 전환 후 화면의 배경·선택·글자 대비를 맞추고 검정색 기본 배경이 남는 문제를 수정했습니다.
- 포커스된 박스의 이중선·강조색을 화면 전체에 통일하고, 도움말·가이드·변경 이력은 목차 초기 포커스와 방향키 선택·목차/본문 이동을 제공합니다.
- About(이 프로그램은) 화면을 배경 클릭이 차단되는 중앙 팝업으로 변경했습니다. 작은 화면에서는 크기를 줄이고 정보를 스크롤합니다.
- 도움말·사용 가이드·버전 변경 이력의 목차 클릭이 뒤쪽 스키마 선택박스로 전달되어 항목 선택이 안 되거나 배경 계정 목록이 나타나는 문제를 수정했습니다.

## [0.7.0] - 2026-10-22

### 추가

- 다크·라이트 테마 선택·저장과 열린 화면의 즉시 색상 갱신, 제한 색상 터미널 대응을 추가했습니다. SQL·PL/SQL 편집기 배경과 문법 강조도 테마에 맞춰 전환합니다.

- 도움말(H) 메뉴에 ‘이 프로그램은(About)’을 추가했습니다. 버전·개발자·이메일·라이선스·프로젝트 주소를 F1과 같은 정보로 제공하며 키보드·마우스 닫기와 정보 복사를 지원합니다.

- 스키마의 일반 테이블을 명시적으로 열어 결과 셀을 편집합니다. 변경 전·후 확인, ROWID와 모든 원래 컬럼의 동시성 검사, 바인드 UPDATE, 시도별 실패 복구와 수동 커밋·롤백을 제공합니다. 일반 SELECT·JOIN·집계·뷰는 읽기 전용입니다.

- 결과 셀 Enter·더블 클릭 상세 보기와 원문 복사·파일 저장을 제공합니다. CLOB/BLOB은 제한된 미리보기와 추가 읽기·전체 스트림 저장, 바이너리 덤프·NULL/빈 값 구분을 지원하며, 저장 실패·취소 시 기존 파일을 보존합니다.

- F9 SELECT 결과를 같은 커서에서 1,000행씩 추가로 가져옵니다. 화면 보관 상한·취소·커서 해제/탭 구분과 가져온 행의 정렬·필터·초기화, 원문 복사·내보내기 연동을 제공합니다. DB 전체 재조회 내보내기와 범위를 구분합니다.

- 결과 그리드 행 번호·행/열 위치, 현재 행/범위/활성 셀 구분, 숫자 정렬·NULL·Unicode 미리보기, 컬럼 너비 메뉴를 제공합니다. 표시 장식과 원문 복사·내보내기를 분리하고 선택 강조 갱신 범위를 줄였습니다.

- 객체·컬럼 권한과 의존/피의존 관계 조회. 상태·DB 링크·가시 범위 표시, 연결 객체 메타데이터 탐색과 뒤로 이동, 원문 복사·제한·트랜잭션 보존을 제공합니다.

- 객체 상세의 읽기 전용 DDL·제약조건·인덱스 조회. Alt+D/C/I와 1/2/3 전환, 조건·참조 컬럼·인덱스 식·상태, 원문 복사·지연 조회·새로고침·제한/오류 안내를 제공하며 사용자 트랜잭션을 유지합니다.

- SQL·소스 편집기 선택형 키맵: 기존 기본 조작·Vim 일부 명령·Notepad++ 편집 키를 설정에 저장합니다. Vim 모드/한글 선택·편집·검색·실행 취소와 Notepad++ 줄 복제·이동·복사, 키맵별 도움말·푸터, 소스 F10 편집 메뉴를 제공합니다.

- Ctrl+Shift+F SQL·PLSQL 정렬. 전체·선택 코드와 소스 편집기에 적용하고 문자열·주석·숫자·연산자 보존 검사, 외부 들여쓰기·커서 유지와 단일 실행 취소를 제공합니다. DB를 실행·컴파일하지 않습니다.

- Ctrl+T 객체·컬럼 자동완성과 후보 필터·명시적 새로고침. SQL·소스 편집기에서 현재 스키마·FROM/JOIN 별칭·인용 이름을 사용하고, 세션별 메타데이터 캐시·대량 후보 제한·실행 취소를 지원합니다.

- 메타데이터 기반 프로시저·함수 실행 화면. 패키지·오버로드 선택, IN/OUT/IN OUT·함수 반환값·기본값·NULL·REF CURSOR 결과를 제공하고 기존 결과 복사·내보내기, 수동 트랜잭션과 DBMS_OUTPUT에 연결했습니다.

- 접속별 DBMS_OUTPUT 켜기·끄기와 별도 출력 창(Alt+P). F9/F5 후 출력 수집, 원문 복사·지우기, 문장별·화면 보관량 제한과 잘림·오류 안내를 제공하며 사용자 트랜잭션을 유지합니다.

### 수정

- 접속·설정 폼을 배경이 분리된 중앙 팝업으로 바꾸고 행간·안쪽 여백을 늘렸습니다. 작은 화면에서는 간격과 버튼 문구를 조절하며, 입력 포커스·선택 화살표·체크박스·버튼 스타일을 통일하고 배경 클릭을 차단합니다.

- 결과 그리드를 헤더 색상 띠·컬럼 구분선·셀 여백·현재 행 표시로 재설계했습니다. 셀 배경의 투명도를 해제해 줄무늬와 범위 강조를 명확히 표시하고, 활성 셀·비포커스 선택·8/16색 팔레트를 구분합니다. 정렬 화살표와 그리드 하단 상태 바를 제공하며 원문 복사·선택 동작은 유지합니다.

- F1 도움말의 편집기 키맵을 8번, 앱 정보를 마지막 9번으로 옮겼습니다. 기본·Vim·Notepad++ 키맵을 공통 조작과 키 그룹별 한 줄로 정리했습니다.

- F1 도움말을 목차와 선택한 주제의 본문으로 분리했습니다. SQL 명령을 실행·파일·편집으로 정리하고 키맵을 별도 주제로 옮겼으며, 0~9 선택·키보드/마우스 탐색·좁은 화면 배치를 제공합니다.

- Oracle 시험 run.sh 직접 실행 시 DB를 자동 기동하고 healthy까지 기다립니다. 종료 시 [Y/n]으로 DB 유지 여부를 선택하며 자동 실행·종료 신호에서는 컨테이너를 정리하고 데이터 볼륨은 보존합니다.

- 자동완성이 식별자 첫 글자에 있는 커서에서도 기존 식별자 전체를 바꾸도록 수정했습니다.

## [0.6.0] - 2026-10-21

### 추가

- SQL 탭 전용 메뉴와 명확한 새 탭·현재 탭 닫기 이름. 편집 메뉴에 실행 취소·다시 실행·잘라내기·붙여넣기·전체 선택을, 보기와 스키마 문맥 메뉴에 새로고침을 추가했습니다. 긴 메뉴는 터미널 높이에 맞춰 스크롤합니다.

- SQL 탭과 PL/SQL 소스 편집기의 구문 색상. Oracle 키워드·함수·타입·문자열(q/nq 포함)·숫자·주석·바인드를 구분하고, 8·16색 터미널용 ANSI 팔레트와 선택 강조 우선을 지원합니다. 원문·저장·실행 SQL은 그대로 유지합니다.

### 수정

- Oracle 시험 실행 스크립트가 앱 종료 후 Compose를 자동으로 내려 메모리를 반환합니다. 오류 종료 시에도 정리를 시도하고 DB 데이터 볼륨은 보존합니다.

- 사용자 설정 파일명을 `Connections.json` 등으로 지정해도 접속 목록이 설정 파일을 덮어쓰지 않도록 대소문자 차이를 포함해 경로 충돌을 피합니다. Windows·macOS CI에서 설정·프로필·암호 파일의 상호 보존을 검사합니다.

- 긴 SQL 파일의 행 번호·단독 `/` 판정을 선형 탐색으로 바꿔 실행 전 분석 지연을 줄였습니다. Linux ARM64의 8만 문장 분석은 약 3.16초에서 83ms로 개선됐으며 기존 바이트 범위·행 번호·SQL/PLSQL 구분을 유지합니다.

- 여러 LazyOra 인스턴스가 접속 목록을 저장할 때 오래된 목록으로 다른 인스턴스의 변경을 덮어쓰지 않도록 충돌을 검사합니다. 프로필·암호 저장과 실패 복구·전체 암호 초기화에 같은 프로필 잠금을 적용하며, 충돌·저장 중 안내와 입력 보존을 제공합니다.

- SQL·내보내기 실행 중 도움말의 Esc는 도움말만 닫고 작업을 유지합니다. 도움말에서 돌아온 메인·내보내기 화면의 Esc로는 계속 작업을 취소할 수 있습니다.

- 재접속 시 미커밋 변경이 있으면 커밋 후 접속·롤백 후 접속·취소를 확인합니다. 새 대상 연결에 실패하거나 접속 중 취소되면 기존 트랜잭션을 유지하고, 트랜잭션 처리 실패 시에도 연결을 전환하지 않습니다.
- 커밋·롤백 실패로 결과를 알 수 없는 세션은 별도 경고를 확인한 뒤에만 연결을 끊고 재접속할 수 있습니다. 이를 커밋·롤백 성공으로 표시하지 않으며 DB에서 결과 확인이 필요함을 안내합니다.

## [0.5.1] - 2026-10-20

### 추가

- 내보내기 공통 256 KiB 쓰기 버퍼와 대용량 성능 측정 도구. CSV·TSV·INSERT·Excel의 10만·100만 행 파일 저장 및 Oracle Free 조회 포함 시간·메모리·파일 전 행 수 검사를 제공합니다.

- 내보내기의 **DB 전체 결과 (재조회)** 범위: 원 SQL·IN 바인드 확인 후 화면 조회 1,000행과 별개로 스트리밍 저장합니다. 앱의 전체 내보내기 행 수·64 MiB·60초 제한을 제거하고, 진행 행 수·취소·기존 파일 보존·Excel 시트 자동 분할을 제공합니다. 재접속·바인드 지우기는 이전 결과의 재조회 정보를 제거하며 SELECT FOR UPDATE는 재조회하지 않습니다.

## [0.5.0] - 2026-10-20

### 추가

- 조회된 결과 전체·선택 범위·현재 행의 CSV·TSV·실제 Excel(.xlsx)·Oracle INSERT 내보내기. 원본 NULL/타입을 보존하고 Excel은 텍스트 셀로 정밀도·수식 모양 값을 유지합니다. INSERT의 대상 테이블·컬럼 매핑, 날짜·숫자·문자열 인용, 덮어쓰기·취소·오류 시 기존 파일 보존을 포함합니다.
- Ctrl+E 예상 실행 계획과 Operation·객체·Cost·Rows 트리·조건식 상세. 원 SQL을 실행하거나 기존 DML을 커밋·롤백하지 않으며 PLAN_TABLE 권한 오류를 안내합니다.
- SQL·PL/SQL·F5의 IN 바인드 변수 입력. 반복 이름·숫자 변수, 문자열·NUMBER·DATE·TIMESTAMP·NULL과 탭별 최근 값 재사용을 지원하며 값을 드라이버 인자로 전달하고 파일·이력에는 저장하지 않습니다.
- F5 SQL·PL/SQL 스크립트 순차 실행, 전체 원문 확인, 첫 오류·취소 중단과 문장별 실행 내역·다중 SELECT 결과 전환. 명시적 COMMIT/ROLLBACK을 지원하며 미지원 SQL*Plus 명령은 사전 차단합니다.
- 여러 SQL 편집 탭과 탭별 커서·선택·스크롤·조회 결과 보존. Ctrl+N/W로 추가·닫기, Ctrl+Tab/Alt+PgDn 및 역방향 키로 전환하며 모든 미저장 탭을 종료 전에 확인합니다. DB 트랜잭션은 공유하고 실행 중 탭 전환·닫기는 잠깁니다.
- F9·Ctrl+Enter로 선택 영역 또는 커서 위치 문장을 실행합니다. SQL 세미콜론과 PL/SQL 별도 줄 `/`, 주석·문자열·q/nq 인용을 구분하고 실제 대상만 위험 확인·이력에 전달합니다.
- SQL 파일 열기(Ctrl+O)·저장(Ctrl+S)·다른 이름으로 저장과 새 문서·닫기. 파일명·미저장 표시, 한영 파일 선택창·메뉴·F1 안내를 제공합니다. 다른 파일 열기·문서 닫기·종료 전 저장/버리기/취소를 확인하며 DB 커밋·롤백 확인과 구분합니다. UTF-8 한글·BOM·LF/CRLF를 지원하고 덮어쓰기·외부 수정 감지·저장 실패 시 편집 내용 보호를 포함합니다.

## [0.1.2] - 2026-10-18

### 추가

- DDL·관리 명령과 최상위 WHERE 없는 UPDATE·DELETE를 실행하기 전 사유·대상 SQL을 보여주고 확인합니다. 기본 선택과 Esc는 취소이며, 명시적으로 확인한 SQL만 제출합니다. 주석·문자열·서브쿼리 속 WHERE는 바깥 조건으로 오인하지 않습니다.
- 선택적 DB 비밀번호 암호화 저장. 최초 마스터 비밀번호 설정·실행 중 잠금 해제, Alt+K/도구 > 암호 관리의 잠금·마스터 변경·전체 초기화와 접속별 저장 해제를 지원합니다. 마스터 자체는 저장하지 않으며 Argon2id·AES-256-GCM을 사용합니다. 기존 비밀번호 미저장 프로필은 그대로 사용할 수 있습니다.

### 수정

- 저장된 언어가 빈 값이면 시스템 로캘을 따릅니다. 한국어(ko) 로캘만 한국어로 표시하며 그 외는 영어를 사용합니다. 명시적으로 저장한 언어는 유지합니다.

## [0.1.1] - 2026-10-18

### 추가

- macOS Intel(AMD64)·Apple Silicon(ARM64) 바이너리를 GitHub CI 빌드·릴리스 첨부·SHA256SUMS에 포함합니다. 로컬 기본 빌드는 Linux ARM64를 유지합니다.

### 변경

- README를 다운로드·빠른 시작·핵심 단축키 중심으로 줄이고, 상세 사용법과 빌드·검증 기록을 별도 문서로 분리합니다.

## [0.1.0] - 2026-10-18

### 주요 단축키 변경

v0.0.1의 F2 접속은 Alt+L, F4 실행은 F9, F5 커밋은 Alt+C, F6 롤백은 Alt+R로 변경했습니다.

| 키 | v0.1.0 동작 |
| --- | --- |
| F2 / Shift+F2 | 쿼리 / 결과 전체화면·복원 |
| F3 / Shift+F3 | 다음 / 이전 찾기 |
| F4 / Ctrl+D | 객체 상세 / 객체명 입력 조회 |
| F6 / F7 / F8 / F10 | 쿼리·결과 전환 / SQL 지우기 / SQL 이력 / 문맥 메뉴 |
| Alt+B / Alt+U / Alt+O | 브라우저 표시·숨김 / 사용자 / 객체 종류 |

설정은 도구 메뉴에서 엽니다. [전체 단축키·릴리스 안내](docs/releases/v0.1.0.md)를 참고하세요.

### 추가

- 종료창의 미커밋 실행 건수·최근 SQL과 내역 보기(Alt+V), 세션 메뉴의 미커밋 내역 보기. 실행 시각·SQL 상세·처리 행 수·성공/오류를 메모리에 기록하며 커밋·롤백 성공 후 비웁니다. 실제 DB 행별 변경 비교는 아닙니다.
- Alt+L 접속 화면 열기, 일반 실행 시 접속 화면 자동 표시(자동 연결하지 않음). 데모는 메인 화면으로 시작합니다.
- Toad 방식의 브라우저 상단 사용자·객체 종류 선택과 하단 객체 목록. 기본 사용자는 접속 계정, 기본 종류는 테이블이며 Alt+U/Alt+O로 선택칸에 이동합니다.
- 상단 메뉴와 공통 명령 정의, F9 실행·F4 객체 상세 조회·Ctrl+C 복사, Alt+C 커밋·Alt+R 롤백. F5 스크립트 실행은 미지원으로 표시합니다.
- 결과 원본 값의 셀·행·사각형 범위 TSV 복사, 드래그/Shift+방향키 선택, OSC 52 미지원 시 복사 내용 보기.
- F2 쿼리·Shift+F2 결과 단일 창 전체화면·복원과 보기 메뉴의 창 최대화(메뉴·상태·푸터 유지). 두 모드의 패널 전환과 선택·스크롤·스키마 표시 상태 유지.
- Toad 기준 F6 쿼리/결과 전환, F7 SQL 지우기(확인·실행 취소 지원), F8 SQL 이력(메모리에 최대 100개), F10/우클릭 문맥 메뉴, Ctrl+D 객체명 입력 조회.
- SQL 찾기(Ctrl+F)·다음/이전 찾기(F3/Shift+F3)·바꾸기(Ctrl+R). 대소문자를 구분한 일반 문자열 검색과 끝에서 순환을 지원합니다.
- 선택 SQL 실행과 Shift+F9 실행 별칭. 선택이 없으면 편집기 전체를 실행합니다.
- Alt+Enter 실행/접속 대체 키와 SecureCRT Ctrl+Enter 매핑 안내, 실제 PTY 입력 검사.
- Windows AMD64·ARM64 실행파일 교차 빌드와 CI·릴리스 포함. 실Windows 실행 검증은 별도입니다.
- 항상 표시하는 종료 확인 팝업. 미커밋 가능 내역이 있으면 커밋 후 종료·롤백 후 종료·계속 사용을 선택하고 변경이 없어도 종료 여부를 확인합니다.
- 왼쪽 스키마 브라우저의 13종 객체 종류: 테이블·뷰·구체화 뷰·함수·프로시저·패키지/본문·시퀀스·동의어·인덱스·트리거·타입/본문.
- 테이블·뷰·구체화 뷰의 컬럼명·데이터 타입·NULL 허용·코멘트 표시와 그 밖의 객체의 이름·종류·상태 조회. 구체화 뷰 저장 테이블의 중복 표시는 제외합니다.
- PL/SQL 소스 조회·편집·컴파일과 행·열별 오류 표시, 함수·프로시저·패키지의 인자·반환값·오버로드 조회. DDL 실행과 미적용 편집 삭제를 확인합니다.
- Alt+B 또는 보기 메뉴의 스키마 창 표시·숨김 토글, Ctrl+R 목록·컬럼 새로고침, 표시 중인 패널의 Tab/Shift+Tab 순환과 마우스 탐색.
- 데모 모드의 샘플 객체 목록·컬럼과 Docker 시험용 뷰. 탐색 중 미완료 트랜잭션 보존을 검증합니다.

### 수정

- 메인 화면 하단 설정 버튼을 제거하고 도구 > 설정에서 접근하도록 정리합니다.
- 메뉴·문맥 메뉴는 포커스 중에도 단일선 테두리를 사용하고 항목·빈 공간의 배경을 같은 회색으로 통일합니다.
- F1 도움말을 현재 화면 조작과 용도별 단축키·안내로 정리합니다. 제목·키 강조, 0~8 항목 이동을 추가하고 개발자·라이선스 정보는 마지막에 모읍니다.
- 폼·상세화면 버튼의 좌우 방향키 순환과 Tab 접근을 지원하고, 선택 버튼을 진한 파랑 배경·흰색 굵은 밑줄 글자로 구분합니다. 8/16색에서도 선택색을 유지합니다.
- 접속·설정·스키마 토글·창 최대화를 메뉴로 이동해 Toad 기능키와의 충돌을 정리합니다. 실행 취소는 Esc, 소스 적용·컴파일은 F9를 사용합니다. F5 스크립트·Ctrl+F9 구문 검사·F11 디버거 계속 실행은 미지원 상태로 예약합니다.
- 직접 입력칸의 흰 배경과 선택박스의 어두운 배경·v 표시를 구분합니다. 접속·설정 화면과 8·16색 환경에도 적용합니다.
- 접속 화면의 저장된 접속 선택과 정보 편집 영역을 분리하고 별칭을 편집 첫 항목으로 배치합니다. 두 영역을 Tab/Shift+Tab으로 순환하며 새 접속 선택 시 기본값을 복원하고 비밀번호를 비웁니다.
- 메인 화면에서 SQL 편집기·결과 표의 포커스와 관계없이 커밋·롤백을 표시합니다. 단축키는 Alt+C·Alt+R입니다.
- 짧은 TNS ACCEPT 응답을 처리하는 go-ora 업스트림 수정을 적용해 구형 Oracle 접속 시 발생한 슬라이스 범위 패닉을 방지합니다.
- 일부 SecureCRT 환경에서 기본 커서 모양 명령의 `q`가 출력되는 문제를 방지합니다.
- 8·16색 터미널에서 입력창 테두리는 파랑, 결과·대화창 테두리는 청록으로 표시하고 포커스된 창의 선을 굵게 표시합니다. 256색·True Color 테마는 유지합니다.

### 개발·문서

- 로컬 기본 `make build`는 Linux ARM64만 생성하며, GitHub CI·Release의 전체 대상 빌드는 `make build-all`로 분리합니다.
- `dev` 기반 feature 개발과 PR 검증, `main` 버전 태그 기반 릴리스 절차를 추가합니다.
- GitHub Actions에서 테스트·vet·Linux AMD64/ARM64 빌드와 릴리스 파일 생성을 구성합니다.
- 변경 이력, 기여·보안·지원·행동 규칙과 이슈·PR 템플릿을 추가합니다.

## [0.0.1] - 2026-10-15

첫 공개 릴리스입니다. 대상 커밋은 `8db2685`입니다.

### 추가

- Oracle Service Name/SID 접속 설정과 별칭별 접속 정보 저장. 비밀번호는 저장하지 않습니다.
- SQL 편집기, 최대 1,000행의 조회 결과 표, 수동 COMMIT/ROLLBACK 및 실행 취소 요청.
- F1 도움말, Ctrl+Enter/F4 실행, 포커스에 따라 바뀌는 하단 단축키 안내.
- 한글·영문 UI, 언어·마우스 설정, 마우스 클릭·스크롤과 입력·선택 영역을 구분하는 테마.
- Docker Compose 기반 Oracle Free 시험 환경과 실DB 검사 도구.
- Linux AMD64/ARM64 정적 실행파일과 SHA256SUMS.
- 화면 우측하단과 `--version` 버전 표시, 도움말의 개발자·AGPL-3.0-only 라이선스 정보.

### 검증 및 제한

- Linux ARM64에서 자동 검사와 실행, Docker Oracle Free에서 Service Name 접속·자료형 조회·DML 롤백을 확인했습니다.
- 이 릴리스 시점에는 실제 CentOS 7.4, 구형 Oracle 및 SID 접속 검증이 완료되지 않았습니다. 이후 호환성 수정은 `Unreleased`에 기록합니다.
- 한 번에 SQL 한 문장 또는 BEGIN/DECLARE 블록 하나를 실행합니다. 여러 문장 일괄 실행, SQL*Plus 스크립트, 바인드 입력, DBMS_OUTPUT 출력은 지원하지 않습니다.

[Unreleased]: https://github.com/leechis7/lazyora/compare/v0.21.0...dev
[0.21.0]: https://github.com/leechis7/lazyora/compare/v0.20.1...v0.21.0
[0.20.1]: https://github.com/leechis7/lazyora/compare/v0.20.0...v0.20.1
[0.20.0]: https://github.com/leechis7/lazyora/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/leechis7/lazyora/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/leechis7/lazyora/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/leechis7/lazyora/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/leechis7/lazyora/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/leechis7/lazyora/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/leechis7/lazyora/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/leechis7/lazyora/compare/v0.12.3...v0.13.0
[0.12.3]: https://github.com/leechis7/lazyora/compare/v0.12.2...v0.12.3
[0.12.2]: https://github.com/leechis7/lazyora/compare/v0.12.1...v0.12.2
[0.12.1]: https://github.com/leechis7/lazyora/compare/v0.12.0...v0.12.1
[0.12.0]: https://github.com/leechis7/lazyora/compare/v0.11.3...v0.12.0
[0.11.3]: https://github.com/leechis7/lazyora/compare/v0.11.2...v0.11.3
[0.11.2]: https://github.com/leechis7/lazyora/compare/v0.11.1...v0.11.2
[0.11.1]: https://github.com/leechis7/lazyora/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/leechis7/lazyora/compare/v0.10.2...v0.11.0
[0.10.2]: https://github.com/leechis7/lazyora/compare/v0.10.1...v0.10.2
[0.10.1]: https://github.com/leechis7/lazyora/compare/v0.10.0...v0.10.1
[0.10.0]: https://github.com/leechis7/lazyora/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/leechis7/lazyora/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/leechis7/lazyora/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/leechis7/lazyora/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/leechis7/lazyora/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/leechis7/lazyora/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/leechis7/lazyora/compare/v0.1.2...v0.5.0
[0.1.2]: https://github.com/leechis7/lazyora/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/leechis7/lazyora/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/leechis7/lazyora/compare/v0.0.1...v0.1.0
[0.0.1]: https://github.com/leechis7/lazyora/releases/tag/v0.0.1
