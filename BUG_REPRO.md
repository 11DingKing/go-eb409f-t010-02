# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

有个接口会把请求打成 panic，请帮我修复。

派单时机舱编号写错（写成一个没注册过的 C-NOPE），POST /api/inspections 返回 201 把任务建起来了；接着调 POST /api/inspections/{id}/start，响应体是：

  {"error":"panic: runtime error: invalid memory address or nil pointer dereference"}

已注册机舱走同一条流程一切正常（start 返回 200）。服务进程没崩，GET /healthz 还是 200，但这条派单彻底废掉，值班员从这个响应里根本看不出哪里填错了。

期望：机舱不存在时要正常返回实体不存在这一类错误，并且错误链里能被 errors.Is 判出 store 的 not found，不能 panic。修复后请保证 go test ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t010-02
- 仓库地址：https://github.com/11DingKing/go-eb409f-t010-02.git
- parent SHA：381fe49b24324a55dea184b79ad6b0c0626e38b4

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t010-02.git bug-repro
cd bug-repro
git checkout --detach 381fe49b24324a55dea184b79ad6b0c0626e38b4
go test ./... -run "^TestStartInspectionForUnregisteredCabinReportsNotFound$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestStartInspectionForUnregisteredCabinReportsNotFound$" -count=1 -v
?   	github.com/ejina/esd/cmd/server	[no test files]
=== RUN   TestStartInspectionForUnregisteredCabinReportsNotFound
    inspection_unknown_cabin_test.go:19: starting an inspection for an unregistered cabin panicked: runtime error: invalid memory address or nil pointer dereference
--- FAIL: TestStartInspectionForUnregisteredCabinReportsNotFound (0.00s)
FAIL
FAIL	github.com/ejina/esd/internal/app	0.041s
?   	github.com/ejina/esd/internal/config	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/domain	0.040s [no tests to run]
?   	github.com/ejina/esd/internal/httpapi	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/notify	0.043s [no tests to run]
?   	github.com/ejina/esd/internal/store	[no test files]
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestStartInspectionForUnregisteredCabinReportsNotFound$" -count=1 -v
?   	github.com/ejina/esd/cmd/server	[no test files]
=== RUN   TestStartInspectionForUnregisteredCabinReportsNotFound
    inspection_unknown_cabin_test.go:19: starting an inspection for an unregistered cabin panicked: runtime error: invalid memory address or nil pointer dereference
--- FAIL: TestStartInspectionForUnregisteredCabinReportsNotFound (0.00s)
FAIL
FAIL	github.com/ejina/esd/internal/app	0.002s
?   	github.com/ejina/esd/internal/config	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/domain	0.002s [no tests to run]
?   	github.com/ejina/esd/internal/httpapi	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/notify	0.002s [no tests to run]
?   	github.com/ejina/esd/internal/store	[no test files]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./... -run '^TestStartInspectionForUnregisteredCabinReportsNotFound$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./... 与 go vet ./... 通过
未注册机舱：不 panic、返回错误且 errors.Is(err, store.ErrNotFound) 为真；已注册机舱的开始巡检仍然成功；不得修改或跳过既有测试
