# BENZHI_README

## 项目说明
- 项目：benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23
- 项目用途：发射台频率切换演练闭环工作台提供从方案建档、启动预检、现场检查点、偏差整改、定向复演到签署封存的完整业务流程，并通过本地 JSON 快照、JSONL 审计日志和原生浏览器页面保证证据可追溯。
- Go 工具链：`golang:1.22`
- 前端工具链：原生 HTML、CSS 和 JavaScript，由 Go 服务直接提供

## 项目描述
- 项目名称：发射台频率切换演练闭环工作台
- 项目介绍：面向广播发射台技术团队的单站频率切换演练工作台，以一次演练个案为聚合根，贯通方案建档、启动预检、过程留痕、偏差处置、定向复演和签署封存，确保每次状态推进都有证据、责任人和可追溯审计记录。项目根目录必须提供简体中文 README.md，说明用途以及标准构建、运行和测试方式。
- 项目概述：面向广播发射台技术团队的单站频率切换演练工作台，以一次演练个案为聚合根，贯通方案建档、启动预检、过程留痕、偏差处置、定向复演和签署封存，确保每次状态推进都有证据、责任人和可追溯审计记录。项目根目录必须提供简体中文 README.md，说明用途以及标准构建、运行和测试方式。
- 核心工作流：演练负责人创建频率切换个案并完成启动预检，将个案从草稿推进为待执行；值班工程师按顺序记录切换检查点，出现偏差时登记分级与临时控制措施，使个案进入待整改；技术负责人批准整改方案后，工程师执行定向复演并提交验证证据；复核员确认全部偏差关闭，签署演练结论并将个案转为只读封存。
- 对外接口：Go 服务在默认地址 127.0.0.1:19081 提供原生 HTML、CSS 和 JavaScript 的浏览器工作台及同源 JSON 接口；支持 -addr=127.0.0.1:<port>，也支持以 PORT 端口号绑定 127.0.0.1:<PORT>，显式 -addr 优先，禁止默认绑定 0.0.0.0；页面包含个案列表、状态步骤条、预检清单、检查点时间线、偏差整改面板、复演证据表单和封存摘要。

## 标准构建、运行和测试命令
进入容器后执行：
cd '/app' && GOTOOLCHAIN=local go build ./...

cd /app && GOTOOLCHAIN=local go run ./cmd/server -addr=127.0.0.1:19081 -self-check

cd '/app' && GOTOOLCHAIN=local go test ./...

## Docker 构建和进入容器
chmod +x build_benzhi_docker.sh

./build_benzhi_docker.sh benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23-amd64 linux/amd64

./build_benzhi_docker.sh benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23-arm64 linux/arm64

docker run -it benzhi-project-4c5824ba-a25b-4437-9a4b-45ff6c77fb23-amd64:latest

## 题目验证命令
1. 预期退出码 0：`go test ./...`
2. 预期退出码 0：`go run ./cmd/server -addr=127.0.0.1:19081 -self-check`
