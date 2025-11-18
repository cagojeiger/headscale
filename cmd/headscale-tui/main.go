package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// ANSI color codes
const (
	colorReset   = "\033[0m"
	colorBold    = "\033[1m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	colorWhite   = "\033[37m"
	colorGray    = "\033[90m"
)

type View int

const (
	MenuView View = iota
	ComponentArchView
	NetworkFlowView
	StateManagementView
	DerpRelayView
	RouteAdvertView
	PolicyFlowView
	ProtocolDetailsView
)

type App struct {
	currentView  View
	subViewIndex int
	reader       *bufio.Reader
}

func NewApp() *App {
	return &App{
		currentView:  MenuView,
		subViewIndex: 0,
		reader:       bufio.NewReader(os.Stdin),
	}
}

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func (a *App) printTitle(title string) {
	fmt.Printf("\n%s%s═══════════════════════════════════════════════════════════════════════════%s\n",
		colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s  %s%s\n", colorBold, colorCyan, title, colorReset)
	fmt.Printf("%s%s═══════════════════════════════════════════════════════════════════════════%s\n\n",
		colorBold, colorCyan, colorReset)
}

func (a *App) printSectionHeader(header string) {
	fmt.Printf("\n%s%s▶ %s%s\n", colorBold, colorYellow, header, colorReset)
}

func (a *App) printHighlight(text string) {
	fmt.Printf("%s%s%s%s", colorBold, colorGreen, text, colorReset)
}

func (a *App) printArrow() {
	fmt.Printf("%s➜ %s", colorMagenta, colorReset)
}

func (a *App) printBox(content string) {
	lines := strings.Split(content, "\n")
	maxLen := 0
	for _, line := range lines {
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}

	fmt.Printf("%s┌", colorBlue)
	for i := 0; i < maxLen+2; i++ {
		fmt.Printf("─")
	}
	fmt.Printf("┐%s\n", colorReset)

	for _, line := range lines {
		padding := maxLen - len(line)
		fmt.Printf("%s│%s %s", colorBlue, colorReset, line)
		for i := 0; i < padding; i++ {
			fmt.Printf(" ")
		}
		fmt.Printf(" %s│%s\n", colorBlue, colorReset)
	}

	fmt.Printf("%s└", colorBlue)
	for i := 0; i < maxLen+2; i++ {
		fmt.Printf("─")
	}
	fmt.Printf("┘%s\n", colorReset)
}

func (a *App) printHelp(help string) {
	fmt.Printf("\n%s%s%s\n", colorGray, help, colorReset)
}

func (a *App) renderMenu() {
	clearScreen()
	a.printTitle("Headscale 네트워크 인프라 아키텍처")

	fmt.Printf("%sTailscale 컨트롤 서버의 오픈소스 구현%s\n\n", colorGray, colorReset)

	menuItems := []string{
		"1. 컴포넌트 아키텍처",
		"2. 네트워크 플로우",
		"3. 상태 관리",
		"4. DERP 릴레이 메커니즘",
		"5. 라우트 광고",
		"6. 정책 적용",
		"7. 프로토콜 상세",
		"q. 종료",
	}

	for _, item := range menuItems {
		a.printArrow()
		fmt.Printf(" %s\n", item)
	}

	a.printHelp("번호를 입력하고 Enter를 누르세요 (예: 1) | q를 눌러 종료")
}

func (a *App) renderComponentArch() {
	clearScreen()
	a.printTitle("컴포넌트 아키텍처")

	diagram := `
┌───────────────────────────────────────────────────────────────────────┐
│                        Tailscale Clients                              │
│                   (iOS, Android, Linux, macOS, Windows)               │
└────────────────────────────┬──────────────────────────────────────────┘
                             │
                             │ Noise Protocol (WebSocket/HTTP/2)
                             │ /ts2021 endpoint
                             ▼
┌───────────────────────────────────────────────────────────────────────┐
│                      Headscale Control Server                         │
├───────────────────────────────────────────────────────────────────────┤
│  ┌────────────────────┐         ┌─────────────────────────────┐      │
│  │   HTTP Handlers    │         │      Noise Protocol         │      │
│  │  - /machine/register        │  - TS2021 handshake         │      │
│  │  - /machine/map    │         │  - EarlyNoise challenge     │      │
│  │  - /api/v1/*       │         │  - Per-connection routing   │      │
│  └─────────┬──────────┘         └──────────────┬──────────────┘      │
│            │                                    │                     │
│            ▼                                    ▼                     │
│  ┌──────────────────────────────────────────────────────────┐        │
│  │              Poll Handler (poll.go)                      │        │
│  │  - MapRequest processing                                 │        │
│  │  - Long-polling sessions                                 │        │
│  │  - Keep-alive (50s + jitter)                             │        │
│  └─────────────────────┬────────────────────────────────────┘        │
│                        │                                              │
│                        ▼                                              │
│  ┌──────────────────────────────────────────────────────────┐        │
│  │           Map Batcher (mapper/batcher.go)                │        │
│  │  - Worker pool for update distribution                   │        │
│  │  - Per-node channels                                     │        │
│  │  - Change types: Full, Patch, Self, Remove, DERP         │        │
│  └─────────────────────┬────────────────────────────────────┘        │
│                        │                                              │
│                        ▼                                              │
│  ┌──────────────────────────────────────────────────────────┐        │
│  │           State Manager (state/state.go)                 │        │
│  │                                                           │        │
│  │  ┌─────────────┐  ┌──────────────┐  ┌────────────────┐  │        │
│  │  │  NodeStore  │  │    Policy    │  │  IP Allocator  │  │        │
│  │  │ (in-memory) │  │   Manager    │  │   (bitmap)     │  │        │
│  │  │   CoW cache │  │  ACL engine  │  │                │  │        │
│  │  └─────────────┘  └──────────────┘  └────────────────┘  │        │
│  │                                                           │        │
│  │  ┌─────────────┐  ┌──────────────┐  ┌────────────────┐  │        │
│  │  │  Database   │  │ Primary      │  │   DERP Map     │  │        │
│  │  │  (GORM)     │  │ Routes       │  │   Manager      │  │        │
│  │  │ SQLite/PG   │  │ HA failover  │  │                │  │        │
│  │  └─────────────┘  └──────────────┘  └────────────────┘  │        │
│  └───────────────────────────────────────────────────────────┘        │
└───────────────────────────────────────────────────────────────────────┘
                             │
                             │ DERP Relay (optional)
                             ▼
┌───────────────────────────────────────────────────────────────────────┐
│                         DERP Servers                                  │
│                  (NAT traversal / firewall relay)                     │
└───────────────────────────────────────────────────────────────────────┘`

	a.printBox(diagram)

	a.printSectionHeader("핵심 컴포넌트")
	fmt.Println()
	a.printArrow()
	a.printHighlight(" Noise Protocol")
	fmt.Println(": 보안 WebSocket/HTTP/2 채널 (TS2021)")
	a.printArrow()
	a.printHighlight(" Poll Handler")
	fmt.Println(": Long-polling MapRequest/MapResponse 프로토콜")
	a.printArrow()
	a.printHighlight(" Map Batcher")
	fmt.Println(": Worker pool을 사용한 효율적인 업데이트 배포")
	a.printArrow()
	a.printHighlight(" State Manager")
	fmt.Println(": 모든 하위 시스템의 중앙 조정자")
	a.printArrow()
	a.printHighlight(" NodeStore")
	fmt.Println(": Copy-on-write 인메모리 캐시 (lock-free)")
	a.printArrow()
	a.printHighlight(" Policy Manager")
	fmt.Println(": ACL 평가 및 피어 관계 계산")
	a.printArrow()
	a.printHighlight(" Database")
	fmt.Println(": 영구 저장소 (SQLite/PostgreSQL)")
	a.printArrow()
	a.printHighlight(" DERP")
	fmt.Println(": NAT 통과 실패 시 릴레이 서버")

	a.printHelp("Enter를 눌러 메뉴로 돌아가기")
}

func (a *App) renderNetworkFlow() {
	clearScreen()
	title := fmt.Sprintf("네트워크 플로우 - 단계 %d/4", a.subViewIndex+1)
	a.printTitle(title)

	flows := []func(){
		a.renderNetworkFlowStep1,
		a.renderNetworkFlowStep2,
		a.renderNetworkFlowStep3,
		a.renderNetworkFlowStep4,
	}

	flows[a.subViewIndex]()

	a.printHelp("n: 다음 단계 | p: 이전 단계 | Enter: 메뉴로 돌아가기")
}

func (a *App) renderNetworkFlowStep1() {
	a.printSectionHeader("1단계: 노드 등록 플로우")

	diagram := `
Client                    Headscale Server
  │                             │
  ├─────── WebSocket ──────────▶│ /ts2021
  │       (Upgrade)              │
  │                              │
  │◀──── Noise Handshake ───────│ EarlyNoise challenge
  │                              │
  ├──── HTTP/2 Established ─────│
  │                              │
  ├─ POST /machine/register ───▶│
  │   (MachineKey, NodeKey)      │
  │                              ├─▶ handleRegister()
  │                              │   ├─ Validate auth
  │                              │   │  (PreAuthKey/OIDC)
  │                              │   ├─ Allocate IPs
  │                              │   ├─ CreateNode()
  │                              │   │  ├─ Save to DB
  │                              │   │  └─ Update NodeStore
  │                              │   └─ Auto-approve routes
  │◀──── Registration OK ────────│
  │     (Node info, IPs)         │`

	a.printBox(diagram)

	a.printSectionHeader("주요 포인트")
	fmt.Println("• Noise 프로토콜이 인증 전에 보안 채널을 보장")
	fmt.Println("• MachineKey는 디바이스를 식별하고, NodeKey는 WireGuard 공개 키")
	fmt.Println("• 설정된 CIDR 범위에서 IP 할당 (v4 및 v6)")
	fmt.Println("• 더 빠른 DERP 연결을 위해 이전 등록의 NetInfo 보존")
}

func (a *App) renderNetworkFlowStep2() {
	a.printSectionHeader("2단계: Long-Polling 세션")

	diagram := `
Client                    Headscale Server
  │                             │
  ├─ POST /machine/map ────────▶│
  │   Stream=true                │
  │   Hostinfo (routes, OS)      │
  │   NetInfo (endpoints, DERP)  │
  │                              ├─▶ NoisePollNetMapHandler()
  │                              │   ├─ newMapSession()
  │                              │   ├─ UpdateNodeFromMapRequest()
  │                              │   │  ├─ Update endpoints
  │                              │   │  ├─ Process route changes
  │                              │   │  └─ Update NodeStore
  │                              │   ├─ Connect()
  │                              │   │  └─ Mark node online
  │                              │   └─ AddNode to batcher
  │                              │
  │◀──── MapResponse ────────────│ Initial network map
  │     (Peers, DERP, DNS, ACLs) │
  │                              │
  │         (connection held open for streaming updates)
  │                              │
  │◀──── Keep-Alive ─────────────│ Every 50-60s
  │                              │`

	a.printBox(diagram)

	a.printSectionHeader("주요 포인트")
	fmt.Println("• HTTP/2 스트림이 실시간 업데이트를 위해 열려 있음")
	fmt.Println("• Keep-alive가 연결 타임아웃 방지 (50s + jitter)")
	fmt.Println("• Hostinfo에는 광고된 라우트, OS 세부정보, 서비스 포함")
	fmt.Println("• NetInfo에는 endpoints (IP:port)와 선호하는 DERP 지역 포함")
}

func (a *App) renderNetworkFlowStep3() {
	a.printSectionHeader("3단계: 상태 업데이트 전파")

	diagram := `
State Change Trigger          Map Batcher           Connected Clients
(route change, new node,      Worker Pool           (long-poll sessions)
 policy update, etc.)
       │                           │                        │
       ├─ Change(ChangeSet) ──────▶│                        │
       │                           ├─ AddWork()             │
       │                           │  ├─ Determine affected nodes
       │                           │  └─ Queue work items   │
       │                           │                        │
       │                           ├─ Workers process       │
       │                           │  ├─ generateMapResponse()
       │                           │  │  ├─ Full update     │
       │                           │  │  ├─ Patch update    │
       │                           │  │  └─ DERP-only       │
       │                           │  └─ Send to channels   │
       │                           │                        │
       │                           ├──── MapResponse ──────▶│ Node A
       │                           ├──── MapResponse ──────▶│ Node B
       │                           └──── MapResponse ──────▶│ Node C`

	a.printBox(diagram)

	a.printSectionHeader("업데이트 타입")
	a.printArrow()
	a.printHighlight(" Full")
	fmt.Println(": 완전한 네트워크 맵 (정책 변경, 새 피어)")
	a.printArrow()
	a.printHighlight(" Patch")
	fmt.Println(": 경량 업데이트 (endpoints, DERP, 온라인 상태)")
	a.printArrow()
	a.printHighlight(" Self")
	fmt.Println(": 노드 자체 속성 업데이트")
	a.printArrow()
	a.printHighlight(" Remove")
	fmt.Println(": 피어 제거 알림")
	a.printArrow()
	a.printHighlight(" DERP")
	fmt.Println(": DERP 맵 업데이트만")

	fmt.Println()
	a.printSectionHeader("최적화")
	fmt.Println("• 일괄 처리로 중복 업데이트 감소")
	fmt.Println("• Worker pool이 동시 MapResponse 생성 가능")
	fmt.Println("• 노드별 채널로 head-of-line blocking 방지")
}

func (a *App) renderNetworkFlowStep4() {
	a.printSectionHeader("4단계: 연결 해제 처리")

	diagram := `
Client                    Headscale Server
  │                             │
  │  (connection lost)          │
  ├─────────────✗               │
                                ├─▶ serveLongPoll exits
                                │   ├─ Start 10s grace timer
                                │   └─ Wait for reconnection
                                │
  ├─ POST /machine/map ────────▶│ (reconnect within 10s)
  │   (resume session)           │
  │                              ├─▶ Connect()
  │                              │   └─ Cancel grace timer
  │◀──── MapResponse ────────────│
  │                              │
                  OR
                                │
  (no reconnection)              │
                                ├─▶ Grace timer expires
                                │   ├─ Disconnect()
                                │   │  └─ Mark node offline
                                │   └─ Notify peers
                                │      (NodeOffline change)`

	a.printBox(diagram)

	a.printSectionHeader("주요 포인트")
	fmt.Println("• 10초 유예 기간으로 빠른 재연결 허용")
	fmt.Println("• 짧은 네트워크 중단 시 플래핑 방지")
	fmt.Println("• 유예 기간 후에만 오프라인 알림 전송")
	fmt.Println("• 오프라인 상태를 반영하도록 피어 맵 업데이트")
	fmt.Println("• 서브넷 라우트가 보조 라우터로 페일오버될 수 있음 (HA)")
}

func (a *App) renderStateManagement() {
	clearScreen()
	title := fmt.Sprintf("상태 관리 - 컴포넌트 %d/3", a.subViewIndex+1)
	a.printTitle(title)

	components := []func(){
		a.renderStateManagementComp1,
		a.renderStateManagementComp2,
		a.renderStateManagementComp3,
	}

	components[a.subViewIndex]()

	a.printHelp("n: 다음 컴포넌트 | p: 이전 컴포넌트 | Enter: 메뉴로 돌아가기")
}

func (a *App) renderStateManagementComp1() {
	a.printSectionHeader("NodeStore - Lock-Free 인메모리 캐시")

	diagram := `
NodeStore
├─ Snapshot (atomic pointer)
│  ├─ nodesByID          map[uint64]*types.Node
│  ├─ nodesByNodeKey     map[key.NodePublic]*types.Node
│  ├─ nodesByMachineKey  map[key.MachinePublic]*types.Node
│  ├─ nodesByUser        map[types.UserID][]*types.Node
│  └─ peersByNode        map[uint64]map[uint64]*types.Node
│
├─ Write Batcher
│  ├─ Queue (100 items or 500ms)
│  └─ Atomic swap on flush
│
└─ PeersFunc (from PolicyManager)
   └─ Pre-calculates peer relationships`

	a.printBox(diagram)

	a.printSectionHeader("Copy-on-Write 패턴")

	fmt.Println()
	fmt.Println("1.", colorBold+"읽기"+colorReset+": 원자 포인터 로드 → 불변 스냅샷 접근")
	fmt.Println("   • 락 필요 없음")
	fmt.Println("   • 항상 일관된 뷰")
	fmt.Println("   • 안전한 동시 읽기")
	fmt.Println()
	fmt.Println("2.", colorBold+"쓰기"+colorReset+": 변경 큐 → 일괄 처리 → 스냅샷 복제 → 변경 적용 → 포인터 스왑")
	fmt.Println("   • 스왑 전까지 독자는 이전 스냅샷 보기")
	fmt.Println("   • 새 독자는 즉시 새 스냅샷 보기")
	fmt.Println("   • 독자를 위한 쓰기 락 없음")

	a.printSectionHeader("성능 이점")
	fmt.Println("• 읽기가 절대 블록되지 않음 (MapRequest 처리에 중요)")
	fmt.Println("• 일괄 쓰기로 스냅샷 변동 감소")
	fmt.Println("• 사전 계산된 인덱스로 조회 가속화")
	fmt.Println("• 피어 맵 캐시 (비용이 큰 정책 평가를 한 번만 수행)")
}

func (a *App) renderStateManagementComp2() {
	a.printSectionHeader("Database Layer - 영구 저장소")

	diagram := `
Schema Overview:

┌─────────────┐     ┌──────────────┐     ┌────────────────┐
│    users    │     │    nodes     │     │ pre_auth_keys  │
├─────────────┤     ├──────────────┤     ├────────────────┤
│ id          │────▶│ user_id      │     │ id             │
│ name        │     │ machine_key  │     │ user_id        │
│ provider_id │     │ node_key     │     │ key            │
│ email       │     │ disco_key    │     │ ephemeral      │
│ provider    │     │ ipv4         │     │ reusable       │
│ (OIDC data) │     │ ipv6         │     │ expiration     │
└─────────────┘     │ endpoints    │     └────────────────┘
                    │ routes       │
                    │ hostinfo     │     ┌────────────────┐
                    │ online       │     │   api_keys     │
                    │ last_seen    │     ├────────────────┤
                    │ expiry       │     │ id             │
                    └──────────────┘     │ prefix         │
                                        │ expiration     │
┌─────────────┐                         │ created_by     │
│  policies   │                         └────────────────┘
├─────────────┤
│ id          │
│ data        │ (ACL JSON)
│ updated_at  │
└─────────────┘`

	a.printBox(diagram)

	a.printSectionHeader("데이터베이스 지원")

	fmt.Println()
	a.printHighlight("SQLite")
	fmt.Println(" (개발 / 단일 인스턴스)")
	fmt.Println("  • Write-Ahead Logging (WAL) 모드")
	fmt.Println("  • 단일 연결 풀 (SQLite 제한)")
	fmt.Println("  • 소규모 배포에 적합 (<100 노드)")
	fmt.Println("  • 빠른 로컬 디스크 접근")
	fmt.Println()
	a.printHighlight("PostgreSQL")
	fmt.Println(" (프로덕션 / 대규모)")
	fmt.Println("  • 구성 가능한 연결 풀")
	fmt.Println("  • 더 나은 동시 쓰기 성능")
	fmt.Println("  • >100 노드에 권장")
	fmt.Println("  • HA 배포 지원")

	a.printSectionHeader("마이그레이션 시스템")
	fmt.Println("• 버전 추적이 있는 GORM 자동 마이그레이션")
	fmt.Println("• squibble을 사용한 스키마 검증")
	fmt.Println("• 외래 키 관리 (SQLite 특별 처리)")
	fmt.Println("• 하위 호환 변경만 허용")
}

func (a *App) renderStateManagementComp3() {
	a.printSectionHeader("상태 동기화 - 일관성 모델")

	writePathDiagram := `
Write Path:

Request Handler
      │
      ▼
┌──────────────────┐
│  Update NodeStore│ ◀── 런타임의 진실 소스
└────────┬─────────┘
         │ (즉시, 블로킹)
         ▼
┌──────────────────┐
│  Persist to DB   │ ◀── 지속성의 진실 소스
└────────┬─────────┘
         │ (비동기, 하지만 확인 대기)
         ▼
┌──────────────────┐
│ Send Change      │
│ Notification     │
└────────┬─────────┘
         │
         ▼
    Map Batcher
         │
         ▼
   Update Clients


Read Path (Runtime):

Request → NodeStore (in-memory) → Response
  ↓
  빠름, DB 쿼리 없음


Read Path (Startup):

Startup → Load from DB → Initialize NodeStore → Ready`

	a.printBox(writePathDiagram)

	a.printSectionHeader("일관성 보장")

	fmt.Println()
	fmt.Println("1.", colorBold+"런타임 일관성"+colorReset)
	fmt.Println("   • 모든 작업이 동일한 NodeStore 스냅샷 보기")
	fmt.Println("   • torn reads 없음 (원자 포인터)")
	fmt.Println("   • 피어 관계 항상 일관성 있음")
	fmt.Println()
	fmt.Println("2.", colorBold+"지속성"+colorReset)
	fmt.Println("   • 알림 전에 DB에 변경 사항 지속")
	fmt.Println("   • 데이터베이스 트랜잭션이 원자성 보장")
	fmt.Println("   • 재시작 시 DB에서 크래시 복구")
	fmt.Println()
	fmt.Println("3.", colorBold+"업데이트 순서"+colorReset)
	fmt.Println("   • NodeStore가 먼저 업데이트됨 (블로킹)")
	fmt.Println("   • 알림 전에 DB 쓰기 완료")
	fmt.Println("   • 클라이언트는 절대 불일치 상태 보지 않음")

	a.printSectionHeader("중요한 불변 조건")
	fmt.Println("• NodeStore == 런타임 중 진실 소스")
	fmt.Println("• Database == 시작 시 진실 소스")
	fmt.Println("• 업데이트 전파: NodeStore → DB → Clients")
	fmt.Println("• DB 지속 전에는 절대 알림 전송하지 않음")
}

func (a *App) renderDerpRelay() {
	clearScreen()
	a.printTitle("DERP 릴레이 메커니즘")

	a.printSectionHeader("DERP: Designated Encrypted Relay for Packets")

	connectionModes := `
┌─────────────────────────────────────────────────────────────┐
│ Mode 1: 직접 연결 (선호)                                     │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│   Node A ──────────────────────────────────────▶ Node B     │
│         WireGuard 암호화 터널                                │
│         (STUN으로 발견)                                      │
│                                                              │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│ Mode 2: DERP 릴레이 (대체)                                   │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│   Node A ────────▶ DERP Server ────────▶ Node B            │
│         암호화          │        암호화                      │
│                         │                                   │
│         다음 경우 사용:                                       │
│         • NAT traversal 실패                                │
│         • 방화벽이 직접 연결 차단                             │
│         • STUN 해결 중 초기 연결                             │
│                                                              │
└─────────────────────────────────────────────────────────────┘`

	a.printBox(connectionModes)

	a.printSectionHeader("DERP 맵 구성")

	fmt.Println()
	fmt.Println("DERP 맵 소스:")
	a.printArrow()
	a.printHighlight(" URLs")
	fmt.Println(": 웹 엔드포인트에서 가져오기 (Tailscale의 공개 DERP 맵)")
	a.printArrow()
	a.printHighlight(" 로컬 파일")
	fmt.Println(": 파일시스템 경로에서 로드")
	a.printArrow()
	a.printHighlight(" 임베디드")
	fmt.Println(": 컴파일 타임에 포함된 구성")
	a.printArrow()
	a.printHighlight(" 자동 발견")
	fmt.Println(": Headscale의 임베디드 DERP 서버")

	a.printSectionHeader("클라이언트 DERP 지역 선택")

	selectionAlgo := `
선택 알고리즘:

1. 모든 DERP 지역에 대한 지연 시간 측정
   ├─ 각 지역에 ping 전송
   ├─ 응답 시간 추적
   └─ 이동 평균 계산

2. 선호 지역 선택
   ├─ 가장 낮은 지연 시간
   ├─ 도달 가능해야 함
   └─ NetInfo.PreferredDERP 업데이트

3. Headscale에 보고
   ├─ MapRequest에 포함
   ├─ Node.Endpoints에 저장
   └─ MapResponse로 피어에게 배포

4. 대체 전략
   ├─ 선호 DERP 도달 불가능 시
   ├─ 다음 낮은 지연 시간 지역 시도
   └─ 항상 연결성 유지`

	a.printBox(selectionAlgo)

	a.printSectionHeader("임베디드 DERP 서버")
	fmt.Println("• derp.server.enabled = true로 구성")
	fmt.Println("• 구성된 포트에서 수신 (기본 3478)")
	fmt.Println("• DERP 맵에 자동 추가")
	fmt.Println("• 사설 네트워크의 지연 시간 감소")
	fmt.Println("• 공개 DERP 서버에 대한 종속성 없음")

	a.printHelp("Enter를 눌러 메뉴로 돌아가기")
}

func (a *App) renderRouteAdvert() {
	clearScreen()
	title := fmt.Sprintf("라우트 광고 - 단계 %d/3", a.subViewIndex+1)
	a.printTitle(title)

	steps := []func(){
		a.renderRouteAdvertStep1,
		a.renderRouteAdvertStep2,
		a.renderRouteAdvertStep3,
	}

	steps[a.subViewIndex]()

	a.printHelp("n: 다음 단계 | p: 이전 단계 | Enter: 메뉴로 돌아가기")
}

func (a *App) renderRouteAdvertStep1() {
	a.printSectionHeader("1단계: 클라이언트의 라우트 광고")

	fmt.Println()
	fmt.Println("클라이언트 구성:")
	fmt.Println(colorYellow + "$ tailscale set --advertise-routes=10.0.0.0/24,10.0.1.0/24" + colorReset)
	fmt.Println()

	diagram := `
Client                    Headscale Server
  │                             │
  ├─ POST /machine/map ────────▶│
  │   Hostinfo {                 │
  │     RoutableIPs: [           │
  │       10.0.0.0/24,           │
  │       10.0.1.0/24            │
  │     ]                        │
  │   }                          │
  │                              ├─▶ UpdateNodeFromMapRequest()
  │                              │   ├─ Parse RoutableIPs
  │                              │   ├─ Store in Node.AnnouncedRoutes
  │                              │   └─ Update NodeStore
  │                              │
  │                              ├─▶ autoApproveRoutes()
  │                              │   ├─ Check policy ACLs
  │                              │   └─ Update ApprovedRoutes
  │                              │
  │◀──── MapResponse ────────────│
  │     (acknowledgment)         │`

	a.printBox(diagram)

	a.printSectionHeader("핵심 개념")
	a.printArrow()
	a.printHighlight(" AnnouncedRoutes")
	fmt.Println(": 클라이언트가 광고하고자 하는 것")
	a.printArrow()
	a.printHighlight(" ApprovedRoutes")
	fmt.Println(": Headscale이 승인한 것 (정책 기반)")
	a.printArrow()
	a.printHighlight(" ActiveRoutes")
	fmt.Println(": announced AND approved의 교집합")
	a.printArrow()
	a.printHighlight(" EnabledRoutes")
	fmt.Println(": Deprecated (announced와 결합)")

	a.printSectionHeader("라우트 상태")
	fmt.Println("1. 클라이언트 광고: → AnnouncedRoutes")
	fmt.Println("2. 정책 평가: → ApprovedRoutes (ACL 허용 시)")
	fmt.Println("3. 둘 다 참이어야 함: → ActiveRoutes (실제 사용)")
	fmt.Println("4. 프라이머리 선택: → 서브넷당 하나의 노드가 프라이머리가 됨")
}

func (a *App) renderRouteAdvertStep2() {
	a.printSectionHeader("2단계: 정책 기반 자동 승인")

	aclExample := `
ACL 구성 예시:

{
  "autoApprovers": {
    "routes": {
      "10.0.0.0/24": ["user:alice", "group:admins"],
      "10.0.1.0/24": ["user:bob"],
      "0.0.0.0/0": ["tag:exit-node"]
    }
  }
}`

	a.printBox(aclExample)

	a.printSectionHeader("자동 승인 프로세스")

	process := `
Node Advertises Route
        │
        ▼
autoApproveRoutes()
        │
        ├─ 각 광고된 라우트에 대해:
        │  ├─ policy.autoApprovers에 라우트 있는지 확인
        │  ├─ 노드 소유자가 허용된 사용자/그룹에 있는지 확인
        │  ├─ 노드에 필요한 태그 있는지 확인
        │  └─ 일치 시: ApprovedRoutes에 추가
        │
        ▼
Update Node.ApprovedRoutes
        │
        ▼
Calculate ActiveRoutes
        │
        ▼
Trigger Route Change Notification
        │
        ▼
Full MapResponse to all peers`

	a.printBox(process)

	a.printSectionHeader("승인 예시")

	fmt.Println()
	fmt.Println(colorGreen + "✓" + colorReset + " Alice의 노드가 10.0.0.0/24 광고")
	fmt.Println("  → 승인됨 (Alice가 이 라우트의 autoApprovers에 있음)")
	fmt.Println()
	fmt.Println(colorRed + "✗" + colorReset + " Bob의 노드가 10.0.0.0/24 광고")
	fmt.Println("  → 승인 안 됨 (Bob이 이 라우트의 autoApprovers에 없음)")
	fmt.Println()
	fmt.Println(colorGreen + "✓" + colorReset + " Bob의 노드가 10.0.1.0/24 광고")
	fmt.Println("  → 승인됨 (Bob이 이 라우트의 autoApprovers에 있음)")
	fmt.Println()
	fmt.Println(colorGreen + "✓" + colorReset + " \"exit-node\" 태그 노드가 0.0.0.0/0 광고")
	fmt.Println("  → 승인됨 (tag:exit-node이 autoApprovers에 있음)")
}

func (a *App) renderRouteAdvertStep3() {
	a.printSectionHeader("3단계: 프라이머리 라우트 선택 & HA 페일오버")

	scenario := `
시나리오: 동일한 서브넷을 광고하는 여러 노드

Node A: AnnouncedRoutes = [10.0.0.0/24], ApprovedRoutes = [10.0.0.0/24]
Node B: AnnouncedRoutes = [10.0.0.0/24], ApprovedRoutes = [10.0.0.0/24]
Node C: AnnouncedRoutes = [10.0.0.0/24], ApprovedRoutes = [10.0.0.0/24]

프라이머리 선택 알고리즘:
        │
        ▼
getPrimaryRoutes()
        │
        ├─ 라우트별로 노드 그룹화
        │  10.0.0.0/24: [Node A, Node B, Node C]
        │
        ├─ 각 라우트에 대해:
        │  ├─ 필터: ActiveRoutes만 (announced AND approved)
        │  ├─ 필터: 온라인 노드만
        │  ├─ 정렬: 노드 ID로 (안정적인 순서)
        │  └─ 선택: 정렬된 목록의 첫 번째 노드
        │
        ▼
프라이머리 라우트:
  10.0.0.0/24 → Node A (primary)

MapResponse의 PrimaryRoutes로 피어에게 배포됨`

	a.printBox(scenario)

	a.printSectionHeader("HA 페일오버 시나리오")

	failover := `
초기 상태:
  Node A: 10.0.0.0/24의 프라이머리 (online)
  Node B: 보조 (online)
  Node C: 보조 (online)

이벤트: Node A 연결 해제
        │
        ▼
Disconnect() 호출
        │
        ├─ NodeStore에서 Node A 오프라인 표시
        ├─ Node A가 어떤 라우트의 프라이머리였는지 확인
        └─ RouteChange 알림 트리거
        │
        ▼
getPrimaryRoutes()
        │
        ├─ 10.0.0.0/24: [Node B, Node C] (Node A 오프라인, 필터링됨)
        ├─ 선택: Node B (정렬된 목록의 첫 번째)
        │
        ▼
새 프라이머리 라우트:
  10.0.0.0/24 → Node B (프라이머리로 승격)

모든 피어에게 Full MapResponse 전송
        │
        ▼
이제 트래픽이 Node B를 통해 라우팅됨`

	a.printBox(failover)

	a.printSectionHeader("스티키 프라이머리 동작")
	fmt.Println("• 현재 프라이머리가 여전히 온라인이고 활성이면 유지")
	fmt.Println("• 현재가 오프라인이거나 더 이상 광고하지 않을 때만 프라이머리 변경")
	fmt.Println("• 짧은 연결 해제 중 불필요한 라우트 플래핑 방지")
	fmt.Println("• 오프라인으로 표시하기 전 유예 기간(10s) 사용")
}

func (a *App) renderPolicyFlow() {
	clearScreen()
	title := fmt.Sprintf("정책 적용 플로우 - 단계 %d/3", a.subViewIndex+1)
	a.printTitle(title)

	steps := []func(){
		a.renderPolicyFlowStep1,
		a.renderPolicyFlowStep2,
		a.renderPolicyFlowStep3,
	}

	steps[a.subViewIndex]()

	a.printHelp("n: 다음 단계 | p: 이전 단계 | Enter: 메뉴로 돌아가기")
}

func (a *App) renderPolicyFlowStep1() {
	a.printSectionHeader("1단계: ACL 정책 구조")

	policyExample := `
정책 파일 예시 (HuJSON 형식):

{
  // 사용자 구성을 위한 그룹
  "groups": {
    "group:admins": ["user:alice", "user:bob"],
    "group:developers": ["user:charlie", "user:diana"]
  },

  // 노드 라벨링을 위한 태그
  "tagOwners": {
    "tag:server": ["group:admins"],
    "tag:exit-node": ["group:admins"],
    "tag:database": ["user:alice"]
  },

  // 접근 제어 규칙
  "acls": [
    {
      "action": "accept",
      "src": ["group:admins"],
      "dst": ["*:*"]  // 관리자는 모든 것에 접근 가능
    },
    {
      "action": "accept",
      "src": ["group:developers"],
      "dst": ["tag:server:22,80,443"]  // 개발자: SSH와 웹
    },
    {
      "action": "accept",
      "src": ["autogroup:self"],  // 특별: 노드 자체 사용자
      "dst": ["autogroup:self:*"]  // 자신의 노드에 접근 가능
    },
    {
      "action": "accept",
      "src": ["tag:server"],
      "dst": ["tag:database:5432"]  // 서버 → DB
    }
  ],

  // 라우트 자동 승인
  "autoApprovers": {
    "routes": {
      "10.0.0.0/8": ["tag:server"],
      "0.0.0.0/0": ["tag:exit-node"]
    }
  }
}`

	a.printBox(policyExample)

	a.printSectionHeader("핵심 구성 요소")
	a.printArrow()
	a.printHighlight(" groups")
	fmt.Println(": 간소화된 ACL을 위한 사용자 모음")
	a.printArrow()
	a.printHighlight(" tagOwners")
	fmt.Println(": 누가 노드에 태그를 할당할 수 있는지")
	a.printArrow()
	a.printHighlight(" acls")
	fmt.Println(": 방화벽과 같은 패킷 필터 규칙")
	a.printArrow()
	a.printHighlight(" autoApprovers")
	fmt.Println(": 자동 라우트 승인")

	a.printSectionHeader("특수 그룹")
	a.printArrow()
	a.printHighlight(" autogroup:self")
	fmt.Println(": 노드 소유자와 일치 (노드별 평가)")
	a.printArrow()
	a.printHighlight(" *")
	fmt.Println(": 모든 노드와 일치하는 와일드카드")
}

func (a *App) renderPolicyFlowStep2() {
	a.printSectionHeader("2단계: 정책 로딩 및 피어 계산")

	lifecycle := `
정책 수명 주기:

Startup / Policy Change
        │
        ▼
ReloadPolicy()
        │
        ├─ 정책 파일 또는 DB 읽기
        ├─ HuJSON 파싱
        ├─ 구문 및 참조 유효성 검사
        └─ ACL 엔진 빌드
        │
        ▼
SetPolicy(policy)
        │
        ├─ PolicyManager에 저장
        ├─ NodeStore에서 RebuildPeerMaps()
        └─ autoApproveNodes() (라우트 승인)
        │
        ▼
PolicyChange 알림
        │
        ▼
모든 클라이언트에 Full MapResponse`

	a.printBox(lifecycle)

	a.printSectionHeader("피어 맵 계산")

	calculation := `
BuildPeerMap(allNodes)
        │
        ├─ 각 노드 N에 대해:
        │  │
        │  ├─ ACL 규칙 평가:
        │  │  ├─ 노드 소유자/태그 가져오기
        │  │  ├─ 각 ACL 규칙 확인
        │  │  ├─ src 일치 (노드 소유자/태그)
        │  │  └─ 허용된 dst 노드 수집
        │  │
        │  ├─ autogroup:self 처리:
        │  │  ├─ 동일 사용자 소유의 모든 노드 찾기
        │  │  └─ 허용된 피어에 추가
        │  │
        │  ├─ 패킷 필터 빌드:
        │  │  ├─ ACL 규칙을 필터 규칙으로 변환
        │  │  ├─ 포트 및 프로토콜 해결
        │  │  └─ WireGuard AllowedIPs 생성
        │  │
        │  └─ 저장: peersByNode[N.ID] = {allowed peers}
        │
        ▼
NodeStore에 사전 계산된 피어 관계 저장됨`

	a.printBox(calculation)

	a.printSectionHeader("평가 예시")

	fmt.Println()
	fmt.Println("노드:")
	fmt.Println("  • Node 1: owner=alice, tags=[]")
	fmt.Println("  • Node 2: owner=alice, tags=[]")
	fmt.Println("  • Node 3: owner=bob, tags=[tag:server]")
	fmt.Println("  • Node 4: owner=charlie, tags=[tag:database]")
	fmt.Println()
	fmt.Println("피어 맵 결과:")
	fmt.Println("  • Node 1 → [Node 2]           (autogroup:self가 alice의 노드와 일치)")
	fmt.Println("  • Node 2 → [Node 1]           (autogroup:self가 alice의 노드와 일치)")
	fmt.Println("  • Node 3 → [Node 4]           (tag:server → tag:database)")
	fmt.Println("  • Node 4 → []                 (아웃바운드 규칙 일치 없음)")
}

func (a *App) renderPolicyFlowStep3() {
	a.printSectionHeader("3단계: 정책을 사용한 MapResponse 생성")

	generation := `
generateMapResponse(node)
        │
        ├─ 사전 계산된 피어 맵 로드
        │  peers = nodeStore.PeersByNode(node.ID)
        │
        ├─ Peers 목록 빌드:
        │  ├─ peers의 각 피어에 대해:
        │  │  ├─ 온라인이거나 최근 오프라인인 경우 포함
        │  │  ├─ 노드 정보, IP, 키 추가
        │  │  ├─ PrimaryRoutes 추가
        │  │  └─ endpoints 추가 (직접 연결용)
        │  │
        │  └─ 만료된 노드 필터 (보이지만 표시됨)
        │
        ├─ PacketFilter 빌드:
        │  ├─ 노드의 정책 필터 규칙 가져오기
        │  ├─ Tailscale 필터 형식으로 변환
        │  └─ 포트/프로토콜 제한 포함
        │
        ├─ DNSConfig 빌드:
        │  ├─ 허용된 피어의 MagicDNS 레코드 추가
        │  ├─ 정책의 추가 레코드 추가
        │  └─ 검색 도메인 구성
        │
        ├─ SSHPolicy 빌드 (활성화된 경우):
        │  ├─ 노드의 SSH 규칙 평가
        │  └─ 허용된 사용자/principals 포함
        │
        └─ 완전한 MapResponse 조립
        │
        ▼
HTTP/2 스트림을 통해 클라이언트에 전송`

	a.printBox(generation)

	a.printSectionHeader("클라이언트 측 적용")
	fmt.Println("• 클라이언트가 PacketFilter 규칙 수신")
	fmt.Println("• AllowedIPs로 WireGuard 구성")
	fmt.Println("• 허용되지 않은 대상에 대한 패킷은 로컬에서 드롭")
	fmt.Println("• 차단된 대상에 대한 트래픽이 클라이언트를 떠나지 않음")
	fmt.Println("• 심층 방어: 서버 정책 + 클라이언트 적용")

	a.printSectionHeader("정책 업데이트 플로우")
	fmt.Println("1. 관리자가 정책 파일 업데이트 또는 API를 통해")
	fmt.Println("2. Headscale이 정책을 검증하고 다시 로드")
	fmt.Println("3. NodeStore가 피어 맵 재빌드")
	fmt.Println("4. 라우트 자동 승인 재평가")
	fmt.Println("5. 모든 클라이언트에 Full MapResponse 전송")
	fmt.Println("6. 클라이언트가 로컬 WireGuard 구성 업데이트")
	fmt.Println("7. 새 정책이 즉시 적용됨")
}

func (a *App) renderProtocolDetails() {
	clearScreen()
	a.printTitle("프로토콜 상세")

	a.printSectionHeader("Headscale 프로토콜 스택")

	stack := `
Application Layer
  │
  ├─ MapRequest/MapResponse (Tailscale 제어 프로토콜)
  │  ├─ 노드 등록
  │  ├─ 네트워크 맵 배포
  │  └─ 실시간 업데이트
  │
  ├─ gRPC API (Headscale 관리)
  │  ├─ 사용자 관리
  │  ├─ 노드 작업
  │  ├─ 라우트 관리
  │  └─ 정책 구성
  │
  └─ REST API (v1)
     └─ gRPC 기능의 하위 집합

Transport Layer
  │
  ├─ HTTP/2 (MapRequest 스트리밍)
  │  ├─ 업데이트를 위한 서버 푸시
  │  ├─ Keep-alive 프레임
  │  └─ 스트림 멀티플렉싱
  │
  └─ WebSocket (초기 업그레이드)
     └─ /ts2021 엔드포인트

Security Layer
  │
  ├─ Noise Protocol (TS2021)
  │  ├─ EarlyNoise 챌린지
  │  ├─ Curve25519 키 교환
  │  └─ 연결별 암호화
  │
  └─ WireGuard (데이터 플레인)
     ├─ ChaCha20-Poly1305 암호화
     ├─ NodeKey 인증
     └─ Forward secrecy

Network Layer
  │
  ├─ IPv4 (100.64.0.0/10 CGNAT 범위)
  │  └─ 노드당 고유 IP
  │
  └─ IPv6 (fd7a:115c:a1e0::/48)
     └─ 노드당 고유 /128`

	a.printBox(stack)

	a.printSectionHeader("업데이트 타입")

	fmt.Println()
	a.printHighlight("Full Update")
	fmt.Println(" (완전한 MapResponse)")
	fmt.Println("  • 모든 피어 포함")
	fmt.Println("  • 모든 패킷 필터 규칙")
	fmt.Println("  • 완전한 DERP 맵")
	fmt.Println("  • 트리거: 정책 변경, 새 피어, 라우트 변경")
	fmt.Println()
	a.printHighlight("Patch Update")
	fmt.Println(" (증분 변경)")
	fmt.Println("  • 변경된 필드만 포함")
	fmt.Println("  • PeersChanged: 피어 ID 목록")
	fmt.Println("  • 특정 피어 업데이트 (endpoints, 온라인 상태)")
	fmt.Println("  • 트리거: endpoint 업데이트, DERP 변경, 온라인/오프라인")
	fmt.Println()
	a.printHighlight("Keep-Alive")
	fmt.Println(" (연결 유지)")
	fmt.Println("  • KeepAlive: true")
	fmt.Println("  • 피어 또는 구성 변경 없음")
	fmt.Println("  • 50-60초마다 전송")
	fmt.Println("  • 연결 타임아웃 방지")

	a.printSectionHeader("보안 속성")
	fmt.Println("• 모든 제어 플레인 트래픽 암호화 (Noise 프로토콜)")
	fmt.Println("• 모든 데이터 플레인 트래픽 암호화 (WireGuard)")
	fmt.Println("• 키는 절대 평문으로 전송되지 않음")
	fmt.Println("• ephemeral 키를 통한 Forward secrecy")
	fmt.Println("• 상호 인증 (MachineKey + NodeKey)")
	fmt.Println("• 연결별 격리 (HTTP/2 연결당 Noise)")

	a.printHelp("Enter를 눌러 메뉴로 돌아가기")
}

func (a *App) handleInput(input string) bool {
	input = strings.TrimSpace(strings.ToLower(input))

	if a.currentView == MenuView {
		switch input {
		case "1":
			a.currentView = ComponentArchView
			a.subViewIndex = 0
		case "2":
			a.currentView = NetworkFlowView
			a.subViewIndex = 0
		case "3":
			a.currentView = StateManagementView
			a.subViewIndex = 0
		case "4":
			a.currentView = DerpRelayView
			a.subViewIndex = 0
		case "5":
			a.currentView = RouteAdvertView
			a.subViewIndex = 0
		case "6":
			a.currentView = PolicyFlowView
			a.subViewIndex = 0
		case "7":
			a.currentView = ProtocolDetailsView
			a.subViewIndex = 0
		case "q", "quit", "exit":
			return false
		}
	} else {
		switch input {
		case "n", "next":
			maxIndex := a.getMaxSubViewIndex()
			if a.subViewIndex < maxIndex {
				a.subViewIndex++
			}
		case "p", "prev", "previous":
			if a.subViewIndex > 0 {
				a.subViewIndex--
			}
		case "", "q", "quit", "back", "menu":
			a.currentView = MenuView
			a.subViewIndex = 0
		}
	}

	return true
}

func (a *App) getMaxSubViewIndex() int {
	switch a.currentView {
	case NetworkFlowView:
		return 3
	case StateManagementView:
		return 2
	case RouteAdvertView:
		return 2
	case PolicyFlowView:
		return 2
	default:
		return 0
	}
}

func (a *App) Run() {
	for {
		switch a.currentView {
		case MenuView:
			a.renderMenu()
		case ComponentArchView:
			a.renderComponentArch()
		case NetworkFlowView:
			a.renderNetworkFlow()
		case StateManagementView:
			a.renderStateManagement()
		case DerpRelayView:
			a.renderDerpRelay()
		case RouteAdvertView:
			a.renderRouteAdvert()
		case PolicyFlowView:
			a.renderPolicyFlow()
		case ProtocolDetailsView:
			a.renderProtocolDetails()
		}

		fmt.Print("\n> ")
		input, err := a.reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}

		if !a.handleInput(input) {
			fmt.Println("\n감사합니다!")
			return
		}
	}
}

func main() {
	app := NewApp()
	app.Run()
}
