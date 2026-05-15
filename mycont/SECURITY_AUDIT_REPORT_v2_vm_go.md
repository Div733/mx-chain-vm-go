# Security Audit Report v2 — mx-chain-vm-go-NewArc
**Scope:** Open findings only
**Mandatory fixes:** 0
**Valid bugs — not mandatory:** 4

---

## Valid Bugs — Not Mandatory

All 4 findings have real vulnerable code. None are exploitable under realistic production conditions — overflow paths all terminate safely via `UseGasBounded`, the FFI buffer is bounded by a signed 32-bit type and only reachable via a compromised executor binary, the duplicate nil check is dead code, and the async TODO is a known deferred fix. Worth fixing for correctness and defence-in-depth but not production blockers.

| ID | File | Severity | Nature |
|---|---|---|---|
| FINDING-1 | `wasmer2/wasmer2Instance.go` | Medium | No upper-bound on FFI buffer — bounded by C.int (32-bit), deploy-time only |
| FINDING-2 | `math/overflow.go` | Medium | `AddUint64`/`MulUint64` saturate to `MaxUint64` — all overflow paths hit `UseGasBounded` safely |
| FINDING-3 | `vmhost/contexts/storage.go` | Low | Duplicate `check.IfNil(host)` — dead code, second check never reached |
| FINDING-4 | `vmhost/hostCore/execution.go` | Medium | Async callback storage deletions lost on failure — acknowledged R2 TODO |

---

## FINDING-1 — No Upper-Bound on FFI Buffer Allocation in `getFunctionNamesConcat`

### Location
`wasmer2/wasmer2Instance.go` — `getFunctionNamesConcat`, lines 193–225

### Vulnerable Code
```go
var bufferLength = cWasmerInstanceExportedFunctionNamesLength(instance.cgoInstance)

if bufferLength < 0 {
    return "", errors.New("cannot read function names: length signal indicates error")
}

var buffer = make([]cChar, bufferLength)  // no upper bound
```

### What the Bug Is
`bufferLength` is `cInt` (`C.int` — signed 32-bit, max ~2 GB). There is no upper-bound cap before `make`. A corrupted Rust executor returning a large positive value could cause a multi-gigabyte allocation and OOM crash. However, this path is only reached during `newCode=true` (contract deployment via `VerifyContractCode`), not on every contract call. Triggering this requires a compromised Rust executor binary — it is not reachable from a malicious WASM contract alone.

### Impact
- OOM crash at contract deployment time if Rust executor is compromised
- Not reachable from deployed WASM contracts under normal conditions

### Severity
**Medium** — Real code defect, not exploitable without a compromised executor binary.

### Fix
```go
const maxFunctionNamesBufferLen = 1 << 20 // 1 MB

if bufferLength > maxFunctionNamesBufferLen {
    return "", errors.New("function names buffer length exceeds maximum")
}
var buffer = make([]cChar, bufferLength)
```

### Effort
3 minutes.

---

## FINDING-2 — `AddUint64` / `MulUint64` Saturate Silently to `MaxUint64`

### Location
`math/overflow.go` — `AddUint64` line 19, `MulUint64` line 47

### Vulnerable Code
```go
func AddUint64(a, b uint64) uint64 {
    res, err := AddUint64WithErr(a, b)
    if err != nil {
        log.Warn("AddUint64 overflow — saturating to MaxUint64", "a", a, "b", b)
        return builtinMath.MaxUint64  // sentinel — callers do not check this
    }
    return res
}
```

### What the Bug Is
On overflow, `MaxUint64` is returned with no error. All gas-critical callers in `metering.go`, `storage.go`, and `baseOps.go` use these helpers without checking for the sentinel. However, tracing every overflow path shows they all terminate safely:

- `deductInitialGas`: `MulUint64` overflow → `initialCost = MaxUint64` → `MaxUint64 > GasProvided` is always true → returns `ErrNotEnoughGas`. Safe.
- `ComputeExtraGasLockedForAsync`: overflow → `MaxUint64` → passed to `UseGasBounded(MaxUint64)` → `gasLeft < MaxUint64` always true → `ErrNotEnoughGas`. Safe.
- `call.GasLocked = MaxUint64` → line 607 `UseGasBounded(call.GasLocked)` → same safe path.
- `checkGas`: `totalGas = MaxUint64` → `MaxUint64 != gasProvided` → returns `ErrInputAndOutputGasDoesNotMatch`. Safe.

No overflow path produces silent incorrect gas billing in practice. The sentinel pattern is fragile by design and should be replaced, but it does not cause exploitable behaviour today.

### Impact
- No exploitable gas bypass under current code paths
- Fragile pattern — a future caller that stores and compares the result without passing to `UseGasBounded` would silently misbehave

### Severity
**Medium** — Real code smell, not currently exploitable.

### Fix
Replace `AddUint64`/`MulUint64` with their error-returning variants in gas-critical paths:
```go
gasToUse, err := math.MulUint64WithErr(costPerByte, uint64(length))
if err != nil {
    return vmhost.ErrNotEnoughGas
}
```

### Effort
30 minutes. Switch all call sites in `metering.go`, `storage.go`, and `baseOps.go` to `WithErr` variants.

---

## FINDING-3 — Duplicate `check.IfNil(host)` in `NewStorageContext`

### Location
`vmhost/contexts/storage.go` — `NewStorageContext`, lines 43 and 51

### Vulnerable Code
```go
if check.IfNil(host) {
    return nil, vmhost.ErrNilVMHost
}
if check.IfNil(blockChainHook) {
    return nil, vmhost.ErrNilBlockChainHook
}
if check.IfNil(host) {   // duplicate — never reached
    return nil, vmhost.ErrNilVMHost
}
```

### What the Bug Is
`check.IfNil(host)` is called twice. The second check is dead code — the first already returned if `host` was nil. Copy-paste error. No incorrect behaviour today.

### Fix
Delete the second `check.IfNil(host)` block (3 lines).

### Effort
1 minute.

---

## FINDING-4 — Async Callback Storage Deletions Lost on Failure

### Location
`vmhost/hostCore/execution.go` — `callSCMethodAsynchronousCallBack`, ~lines 490–510

### Vulnerable Code
```go
// TODO matei-p R2 Returning an error here will cause the VMOutput to be
// empty (due to CreateVMOutputInCaseOfError()). But in release 2 of
// Promises, CreateVMOutputInCaseOfError() should still contain storage
// deletions caused by AsyncContext cleanup, even if callbackErr != nil and
// was returned here. The storage deletions MUST be persisted in the data
// trie once R2 goes live.
if !isCallComplete {
    return callbackErr
}
```

### What the Bug Is
When an async callback fails, `CreateVMOutputInCaseOfError` produces an empty `VMOutput`. Storage deletions from `AsyncContext` cleanup are not included and not persisted to the data trie, leaving stale async context entries in storage. Acknowledged by the team as a required R2 fix.

### Fix
Implement the R2 fix: extract async context storage deletions before the error path discards the output and include them in `CreateVMOutputInCaseOfError`.

### Effort
Tracked as R2 work item. Requires async context redesign.

---

## Security Guarantees

✅ 0 exploitable gas bypass paths

✅ 0 remotely exploitable fund theft or state corruption paths

✅ 0 overflow paths that produce silent incorrect gas billing under current code

✅ All overflow paths terminate safely via `UseGasBounded` or `ErrNotEnoughGas`

---

## Fix Priority

| Order | ID | File | Severity | Effort |
|---|---|---|---|---|
| 1st | FINDING-2 | `math/overflow.go` + callers | Medium | 30 min |
| 2nd | FINDING-1 | `wasmer2/wasmer2Instance.go` | Medium | 3 min |
| 3rd | FINDING-4 | `vmhost/hostCore/execution.go` | Medium | R2 work item |
| 4th | FINDING-3 | `vmhost/contexts/storage.go` | Low | 1 min |

**Total non-R2 fix time: ~34 minutes.**
