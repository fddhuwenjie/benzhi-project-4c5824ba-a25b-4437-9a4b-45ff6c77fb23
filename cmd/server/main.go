package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	application "benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/application"
	httpapi "benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/http"
	"benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23/internal/storage"
)

const defaultAddr = "127.0.0.1:19081"

func main() {
	addrFlag := flag.String("addr", "", "HTTP 监听地址，必须是回环地址")
	selfCheck := flag.Bool("self-check", false, "执行有界 HTTP 全流程自检")
	dataDir := flag.String("data-dir", "", "本地 JSON 数据目录")
	flag.Parse()
	addr, err := resolveAddr(*addrFlag, os.Getenv("PORT"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *selfCheck {
		if err := runSelfCheck(addr); err != nil {
			fmt.Fprintln(os.Stderr, "自检失败:", err)
			os.Exit(1)
		}
		fmt.Println("自检通过")
		return
	}
	root := *dataDir
	if root == "" {
		root = filepath.Join(".", "data")
	}
	if err := runServer(addr, root); err != nil {
		fmt.Fprintln(os.Stderr, "服务退出:", err)
		os.Exit(1)
	}
}

func resolveAddr(explicit, port string) (string, error) {
	addr := explicit
	if addr == "" && port != "" {
		addr = "127.0.0.1:" + port
	}
	if addr == "" {
		addr = defaultAddr
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("监听地址格式无效: %w", err)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return "", errors.New("监听地址必须绑定回环地址")
	}
	return addr, nil
}

func runServer(addr, root string) error {
	repository, err := storage.Open(root)
	if err != nil {
		return err
	}
	service := application.NewService(repository, application.SystemClock{}, nil)
	server := httpapi.NewHTTPServer(addr, httpapi.NewHandler(service))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

type checkClient struct {
	base   string
	client *http.Client
	seq    int
}

func runSelfCheck(addr string) error {
	root, err := os.MkdirTemp("", "frequency-drill-self-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	repository, err := storage.Open(root)
	if err != nil {
		return err
	}
	service := application.NewService(repository, application.SystemClock{}, nil)
	server := httpapi.NewHTTPServer(addr, httpapi.NewHandler(service))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(listener) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		<-serveDone
	}()
	client := &checkClient{base: "http://" + addr, client: &http.Client{Timeout: 3 * time.Second}}
	for attempt := 0; attempt < 30; attempt++ {
		if response, requestErr := client.client.Get(client.base + "/healthz"); requestErr == nil {
			response.Body.Close()
			break
		}
		time.Sleep(20 * time.Millisecond)
		if attempt == 29 {
			return errors.New("HTTP 服务未能启动")
		}
	}
	return client.workflow()
}

func (c *checkClient) workflow() error {
	view, err := c.post("/api/drills", map[string]any{"request_id": c.id(), "actor": "工程师甲", "site_code": "TX-CHECK", "target_frequency": "103.7MHz", "fallback_path": "备链B", "planned_start_at": time.Now().Add(-time.Minute).UTC(), "lead_engineer": "工程师甲", "participant_roles": []string{"值班工程师", "技术负责人", "复核员", "工程师乙"}})
	if err != nil {
		return err
	}
	caseData := view["case"].(map[string]any)
	id := caseData["id"].(string)
	revision := int64(caseData["revision"].(float64))
	for _, category := range []string{"personnel_confirmation", "equipment_status", "rollback_path", "monitoring_validation"} {
		view, err = c.post("/api/drills/"+id+"/preflight", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲", "category": category, "requirement": category + " 已核验", "result": "pass", "evidence_ref": "pf-" + category})
		if err != nil {
			return err
		}
		revision = getRevision(view)
	}
	view, err = c.post("/api/drills/"+id+"/submit", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲"})
	if err != nil {
		return err
	}
	revision = getRevision(view)
	checkpointIDs := make([]string, 0, 4)
	for index, code := range []string{"switch_started", "path_transfer"} {
		view, err = c.post("/api/drills/"+id+"/checkpoints", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲", "code": code, "measured_value": fmt.Sprintf("%d", index+1), "unit": "状态", "outcome": "pass", "evidence_ref": "cp-" + code})
		if err != nil {
			return err
		}
		revision = getRevision(view)
		checkpointIDs = append(checkpointIDs, lastCheckpointID(view))
	}
	view, err = c.post("/api/drills/"+id+"/deviations", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲", "checkpoint_id": checkpointIDs[1], "severity": "medium", "impact": "备链切换读数短时波动"})
	if err != nil {
		return err
	}
	revision = getRevision(view)
	deviationID := lastDeviationID(view)
	view, err = c.post("/api/drills/"+id+"/deviations/"+deviationID+"/contain", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲", "containment": "保持备链并增加人工监听"})
	if err != nil {
		return err
	}
	revision = getRevision(view)
	view, err = c.post("/api/drills/"+id+"/deviations/"+deviationID+"/plan", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲", "owner": "工程师乙", "due_at": time.Now().Add(2 * time.Hour).UTC(), "target_checkpoints": []string{"path_transfer"}, "criteria": "读数稳定且监听无异常"})
	if err != nil {
		return err
	}
	revision = getRevision(view)
	view, err = c.post("/api/drills/"+id+"/deviations/"+deviationID+"/review", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "技术负责人", "decision": "approve", "note": "方案可执行"})
	if err != nil {
		return err
	}
	revision = getRevision(view)
	view, err = c.post("/api/drills/"+id+"/deviations/"+deviationID+"/reruns", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲", "checkpoint_code": "path_transfer", "measured_value": "稳定", "outcome": "pass", "evidence_ref": "rerun-path-transfer"})
	if err != nil {
		return err
	}
	revision = getRevision(view)
	for _, code := range []string{"frequency_stable", "monitor_confirmed"} {
		value, unit := "正常", "状态"
		if code == "frequency_stable" {
			value, unit = "103.7", "MHz"
		}
		view, err = c.post("/api/drills/"+id+"/checkpoints", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "工程师甲", "code": code, "measured_value": value, "unit": unit, "outcome": "pass", "evidence_ref": "cp-" + code})
		if err != nil {
			return err
		}
		revision = getRevision(view)
	}
	view, err = c.post("/api/drills/"+id+"/archive", map[string]any{"request_id": c.id(), "expected_revision": revision, "actor": "复核员", "conclusion": "频率切换与定向复演均通过，证据完整"})
	if err != nil {
		return err
	}
	if view["case"].(map[string]any)["status"] != "archived" {
		return errors.New("封存状态未生成")
	}
	archive, err := c.get("/api/drills/" + id + "/archive")
	if err != nil || archive["hash_valid"] != true {
		return errors.New("封存摘要哈希校验失败")
	}
	if _, status, _ := c.postStatus("/api/drills/"+id+"/preflight", map[string]any{"request_id": c.id(), "expected_revision": getRevision(view), "actor": "工程师甲", "category": "equipment_status", "requirement": "重复写入", "result": "pass", "evidence_ref": "late"}); status != http.StatusConflict {
		return errors.New("封存后写请求未被拒绝")
	}
	if _, err := c.get("/api/drills/" + id + "/audit?event_type=case_archived&limit=1"); err != nil {
		return err
	}
	return nil
}

func (c *checkClient) id() string { c.seq++; return fmt.Sprintf("self-check-%d", c.seq) }

func (c *checkClient) post(path string, body map[string]any) (map[string]any, error) {
	value, _, err := c.postStatus(path, body)
	return value, err
}

func (c *checkClient) postStatus(path string, body map[string]any) (map[string]any, int, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}
	request, err := http.NewRequest(http.MethodPost, c.base+path, strings.NewReader(string(raw)))
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(request)
	if err != nil {
		return nil, 0, err
	}
	defer response.Body.Close()
	decoded := map[string]any{}
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		return nil, response.StatusCode, err
	}
	if response.StatusCode >= 300 {
		return decoded, response.StatusCode, fmt.Errorf("请求 %s 返回 %d: %v", path, response.StatusCode, decoded)
	}
	return decoded, response.StatusCode, nil
}

func (c *checkClient) get(path string) (map[string]any, error) {
	response, err := c.client.Get(c.base + path)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return nil, fmt.Errorf("GET %s 返回 %d", path, response.StatusCode)
	}
	decoded := map[string]any{}
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return decoded, nil
}

func getRevision(view map[string]any) int64 {
	return int64(view["case"].(map[string]any)["revision"].(float64))
}
func lastCheckpointID(view map[string]any) string {
	values := view["case"].(map[string]any)["checkpoints"].([]any)
	return values[len(values)-1].(map[string]any)["id"].(string)
}
func lastDeviationID(view map[string]any) string {
	values := view["case"].(map[string]any)["deviations"].([]any)
	return values[len(values)-1].(map[string]any)["id"].(string)
}
