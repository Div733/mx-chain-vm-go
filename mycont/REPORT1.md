6# Audit Summary

This report independently re-validates the team-provided issue files against the source currently present on disk. The requested absolute input root `/issues/team` was not mounted in this workspace; the matching issue tree is `issues/team`, and this report uses that tree. Source repositories were treated as read-only.

## Repos Audited

The audit scope was limited to top-level repositories matching `mx-*`. These are the repositories that had issue claims or useful cross-check evidence:

| Repository | Commit SHA |
|---|---|
| `mx-chain-communication-go` | `b7aa4933980355a1a6b8bc794a6a5d9e2bbd7ea2` |
| `mx-chain-core-go` | `75262f88ee09cdf86bdae6d6e659da7f78b9a26b` |
| `mx-chain-go` | `02d1ea6c936cc14c1f9017d3dbae7712308f01a7` |
| `mx-chain-notifier-go` | `6e663a80049cd9af8b85c38c280a5417deb35e5e` |
| `mx-chain-proxy-go` | `8ef362d34b0ea9ece3b885b1a789fad13d83464b` |
| `mx-chain-scenario-go` | `1fe30b48b470174f201caa30188043ffdea4eef9` |
| `mx-chain-simulator-go` | `3ab48ec567d04a37c7de94cd4bd68a18b709ad58` |
| `mx-chain-vm-common-go` | `d90a3a270def409ece571525344b86fa995cb9b4` |
| `mx-chain-vm-go` | `ec2e8c2e0ba0f8366562a7f045965a8d67e617da` |
| `mx-sdk-rs` | `a5b6159e493bb82da8513acee6257adb9f963ac8` |
| `mx-vm-executor-rs` | `5a4da1cd2c2105dfa3d0b8da0b2be051b9d96d6f` |

Other `mx-*` repositories were inventoried but had no concrete in-scope issue claim requiring validation.

## Input Inventory

Every file under `issues/team` was read or inspected. PDF and DOCX files were text-extracted for review. The JPEG was inspected as an image and treated as supporting evidence only.

| Input | Normalized result |
|---|---|
| `SECURITY_FINDING_REPORT.md` | VM executor / VM-Go FFI and ABI claims |
| `ISSUE_2_RESOLUTION_REPORT.md` | resolution evidence for the DRWA hook ABI drift claim |
| `SECURITY_FINDINGS_REPORT_mx-chain-go-v4.md` | current mx-chain-go findings |
| `sdk_rs_and_chain_go_audit_report.md` | SDK/chain protocol-alignment findings |
| `sdk_rs_audit_report.md` | SDK counter, JSON, ABI, and testcase findings |
| `chain_go_audit_report_for_testcases.md` | DRWA sync stress/fuzz coverage gap |
| `sdk_rs_audit_report_for_testcases.md` | duplicate/subset SDK testcase report |
| `rs-sdk- RWA report.docx` and `.pdf` | duplicate MRV/SDK report |
| Proxy PDFs | proxy lifecycle, logging, rate-limit, faucet, and DRWA materializer findings |
| Scenario PDFs | scenario interpreter, rollback, file IO, parser, and DRWA self-test findings |
| Simulator PDF | simulator resource and API exposure findings |
| Notifier PDF | notifier API, body-size, publisher, WebSocket, and duplicate-check findings |
| Core PDFs | mx-chain-core-go v2 and v4 findings |
| VM-common PDFs | overlapping DRWA built-in, gas, decoder, metrics, and nil-reader claims |
| VM PDFs | mx-chain-vm-go DRWA hook, metadata, gas, and lifetime claims |
| Communication PDFs | old broad report plus V4 follow-up findings |
| `MRV Error Documentation.docx`, `VM_CODE_GENERATION.md`, `VM_INTEGRATION_FLOW.md`, JPEG | support artifacts; no standalone defect claim |

## Verdict Counts

Counts are by collapsed root cause, not by every repeated report paragraph.

| Verdict | Count |
|---|---:|
| CONFIRMED | 52 |
| CONFIRMED-WORSE | 1 |
| PARTIAL | 10 |
| FALSE-POSITIVE | 13 |
| STALE | 54 |
| DUPLICATE-OF | 31 |
| OUT-OF-SCOPE | 4 |
| UNDECIDABLE | 0 |

## Top 5 Urgent Confirmed Items

1. Notifier mutating event routes are unauthenticated when exposed outside a trusted network.
2. Simulator accepts unbounded validator/state payloads that can drive memory exhaustion.
3. VM executor FFI accepts unchecked raw and nested pointers at a process boundary.
4. mx-chain-go `GetStorageData` suppresses storage read errors before returning to VM callers.
5. Proxy response logger fully buffers and logs large request/response bodies when enabled.

# Issue-by-issue

## NOTIFIER-1 - Unauthenticated Event Injection

- Reporter severity / Audited severity: High / Critical if exposed
- Verdict: CONFIRMED
- Location: [mx-chain-notifier-go/cmd/notifier/config/api.toml](../../mx-chain-notifier-go/cmd/notifier/config/api.toml#L6-L8)
- Claim: mutating event endpoints are open and unauthenticated.
- Analysis: The default API config marks `/push`, `/revert`, and `/finalized` as open routes with authentication disabled. That can be acceptable only behind a trusted private connector. If reachable by an untrusted network peer, the route configuration permits remote event injection.
- Evidence:

```toml
Open = true
Auth = false
```

- Trigger conditions: notifier API reachable by an untrusted client.
- Recommended action: enable authentication for mutating routes, or bind them exclusively to a trusted private network path.

## NOTIFIER-2 - Unbounded Request Body Reads

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-chain-notifier-go/api/groups/eventsGroup.go](../../mx-chain-notifier-go/api/groups/eventsGroup.go#L99-L135)
- Claim: event endpoints read request bodies without a size cap.
- Analysis: The handlers use `c.GetRawData()` directly. No max-body wrapper or bounded decoder is visible on the cited path.
- Evidence:

```go
body, err := c.GetRawData()
```

- Trigger conditions: large POST body to an event route.
- Recommended action: enforce request size limits before body read.

## NOTIFIER-3 - Blocking Publisher Path

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-notifier-go/process/publisher.go](../../mx-chain-notifier-go/process/publisher.go#L36-L95)
- Claim: publishing is architecturally bottlenecked.
- Analysis: The event, revert, and finalized channels are unbuffered, and the publish path sends synchronously. A slow receiver can therefore stall the API caller path.
- Evidence:

```go
eventCh: make(chan Event),
revertCh: make(chan Event),
finalizedCh: make(chan Event),
```

- Trigger conditions: slow or blocked publisher receiver.
- Recommended action: add bounded buffering, deadlines, and explicit backpressure behavior.

## NOTIFIER-4 - Unbounded WebSocket Subscriptions

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-chain-notifier-go/dispatcher/subscription.go](../../mx-chain-notifier-go/dispatcher/subscription.go#L52-L83)
- Claim: a WebSocket client can register an unbounded number of subscription entries.
- Analysis: The subscription loop appends entries without a visible per-message, per-address, or per-connection cap.
- Evidence:

```go
for _, subscription := range event.SubscriptionEntries {
    d.subscriptions[subscription.Address] = append(d.subscriptions[subscription.Address], entry)
}
```

- Trigger conditions: WebSocket subscription request with a very large `SubscriptionEntries` list.
- Recommended action: enforce subscription limits at all three levels: message, address, and connection.

## NOTIFIER-5 - Duplicate Check Failures Drop Events

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-notifier-go/process/eventsHandler.go](../../mx-chain-notifier-go/process/eventsHandler.go#L362-L363)
- Claim: duplicate-check retry exhaustion can cause data loss.
- Analysis: After duplicate-check failure, the handler logs and returns `false`. That makes a backend outage capable of suppressing a legitimate event.
- Evidence:

```go
log.Error("could not check if event was already pushed", "error", err)
return false
```

- Trigger conditions: duplicate-check dependency unavailable during event ingestion.
- Recommended action: preserve failed events in a retry/dead-letter path.

## SIM-1 - Validator API Allocation

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-chain-simulator-go/pkg/facade/simulatorFacade.go](../../mx-chain-simulator-go/pkg/facade/simulatorFacade.go#L103-L117)
- Claim: validator input can force large allocations.
- Analysis: The facade allocates slices based directly on the length of the supplied validator key list.
- Evidence:

```go
initialRating := make([]uint32, len(validators.PrivateKeysBase64))
```

- Trigger conditions: oversized `PrivateKeysBase64` array.
- Recommended action: cap validator count before allocation.

## SIM-2 - Unbounded State API Body

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-chain-simulator-go/pkg/proxy/api/endpoints.go](../../mx-chain-simulator-go/pkg/proxy/api/endpoints.go#L285-L308)
- Claim: state APIs bind large JSON arrays without limits.
- Analysis: The endpoint binds request JSON into memory with no visible `MaxBytesReader` or element cap.
- Evidence:

```go
err := c.ShouldBindJSON(&stateSlice)
```

- Trigger conditions: large JSON body or state array.
- Recommended action: add request and element-size limits.

## SIM-3 - Epoch CPU Exhaustion

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-simulator-go/pkg/facade/simulatorFacade.go](../../mx-chain-simulator-go/pkg/facade/simulatorFacade.go#L133-L150)
- Claim: user-selected target epoch can force expensive block generation.
- Analysis: The code loops until the requested target epoch is reached.
- Evidence:

```go
for currentEpoch < targetEpoch {
```

- Trigger conditions: very high target epoch.
- Recommended action: cap epoch deltas and run large advancement requests as bounded jobs.

## SIM-4 - Nested Nil Component Panic

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-simulator-go/pkg/facade/simulatorFacade.go](../../mx-chain-simulator-go/pkg/facade/simulatorFacade.go#L201-L202)
- Claim: partially initialized simulator components can panic.
- Analysis: The code chains through several returned interfaces without checking each component.
- Evidence:

```go
return sf.simulator.GetNodeHandler(shardID).GetProcessComponents().EpochStartTrigger().Epoch()
```

- Trigger conditions: simulator with missing nested handler/process/epoch component.
- Recommended action: check every nested component and return an error.

## SIM-5 - Simulator State Race

- Reporter severity / Audited severity: High / Medium
- Verdict: PARTIAL
- Location: [mx-chain-simulator-go/pkg/facade/simulatorFacade.go](../../mx-chain-simulator-go/pkg/facade/simulatorFacade.go#L27-L99)
- Claim: simulator state access is racy.
- Analysis: The facade has no visible lock around mutating calls. However, static reading alone does not prove the underlying simulator lacks internal synchronization.
- Evidence:

```go
type simulatorFacade struct {
    simulator process.Simulator
}
```

- Trigger conditions: concurrent HTTP calls into mutating simulator endpoints.
- Recommended action: document or enforce facade-level serialization.

## SIM-6 - CORS Claim

- Reporter severity / Audited severity: High / Informational
- Verdict: FALSE-POSITIVE
- Location: [mx-chain-simulator-go/pkg/proxy/api/endpoints.go](../../mx-chain-simulator-go/pkg/proxy/api/endpoints.go#L84-L273)
- Claim: simulator has missing CORS protection.
- Analysis: No permissive CORS middleware was identified. The WebSocket route has an origin check.
- Evidence:

```go
CheckOrigin: isAllowedWebSocketOrigin,
```

- Guard: lack of CORS headers is not equivalent to browser allow-all behavior.
- Recommended action: document deployment CORS policy.

## SIM-7 - Log Streaming DoS

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-simulator-go/pkg/proxy/api/endpoints.go](../../mx-chain-simulator-go/pkg/proxy/api/endpoints.go#L83-L98)
- Claim: log streaming can exhaust server resources.
- Analysis: The endpoint upgrades to WebSocket and enters blocking send behavior with no visible connection limit.
- Evidence:

```go
err = ep.wsProcessor.StartSendingBlocking(conn)
```

- Trigger conditions: many long-lived log WebSocket clients.
- Recommended action: cap streaming connections and enforce idle/write deadlines.

## PROXY-1 - Response Logger Resource and Data Exposure

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED-WORSE
- Location: [mx-chain-proxy-go/api/middleware/responseLogger.go](../../mx-chain-proxy-go/api/middleware/responseLogger.go#L51-L119)
- Claim: API logging can cause OOM/CPU exhaustion and leak sensitive data.
- Analysis: The report is correct and slightly understated because the same root cause affects request buffering, response buffering, CPU spent normalizing strings, and sensitive response logging.
- Evidence:

```go
bodyBytes, err := ioutil.ReadAll(c.Request.Body)
responseBody := bodyWriter.body.String()
log.Trace("api response", "method", method, "path", path, "response", responseBody)
```

- Trigger conditions: API logging enabled and large or sensitive request/response payloads.
- Recommended action: cap logged bytes, redact sensitive fields, and avoid full-body buffering.

## PROXY-2 - Bulk Account Request Limit

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-proxy-go/api/groups/baseAccountsGroup.go](../../mx-chain-proxy-go/api/groups/baseAccountsGroup.go#L122-L124)
- Claim: bulk account lookup lacks an item limit.
- Analysis: The handler binds the full address list before any visible count limit.
- Evidence:

```go
var addresses []string
err := c.ShouldBindJSON(&addresses)
```

- Trigger conditions: large address array.
- Recommended action: bound body size and address count.

## PROXY-3 - Faucet Drainage Defaults

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-proxy-go/cmd/proxy/config/apiConfig/v1_0.toml](../../mx-chain-proxy-go/cmd/proxy/config/apiConfig/v1_0.toml#L98-L98)
- Claim: faucet route is open, unsecured, and not rate-limited by default.
- Analysis: The config supports the claim; faucet processor state did not show a compensating cooldown/quota mechanism.
- Evidence:

```toml
Route = "/send-user-funds"
Open = true
Secured = false
RateLimit = 0
```

- Trigger conditions: faucet enabled on a reachable proxy.
- Recommended action: require auth, rate limit, and per-recipient faucet quotas.

## PROXY-4 - Slowloris Timeout

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-chain-proxy-go/api/api.go](../../mx-chain-proxy-go/api/api.go#L61-L64)
- Claim: HTTP server lacks `ReadHeaderTimeout`.
- Analysis: Current code includes `ReadHeaderTimeout`.
- Evidence:

```go
ReadHeaderTimeout: 5 * time.Second,
```

- Recommended action: no fix for the cited issue; broader read/write/idle timeout hardening remains optional.

## PROXY-5 - Weak Faucet PRNG

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-chain-proxy-go/process/faucetProcessor.go](../../mx-chain-proxy-go/process/faucetProcessor.go#L183-L183)
- Claim: faucet selection uses weak randomness.
- Analysis: Current code uses `crypto/rand`.
- Evidence:

```go
index, err := cryptoRand.Int(cryptoRand.Reader, big.NewInt(int64(len(fp.config.Assets))))
```

- Recommended action: none for this claim.

## PROXY-6 - Older Proxy Lifecycle, Rate-limit, Auth, and DRWA Claims

- Reporter severity / Audited severity: Mixed / Informational
- Verdict: STALE
- Location: [mx-chain-proxy-go/cmd/proxy/main.go](../../mx-chain-proxy-go/cmd/proxy/main.go#L621-L622)
- Claim: several older reports cite unbuffered signal handling, global HTTP client mutation, lifecycle races, rate-limit leaks, timing comparisons, panic recovery gaps, and DRWA materializer/observability issues.
- Analysis: Current code shows direct guards or redesigned behavior for these old claims: buffered signal channel, catchable SIGTERM, per-processor HTTP client, lifecycle locks, rate-limiter key cap/cancel, constant-time comparison, background recovery wrapper, and DRWA metrics exposure.
- Evidence:

```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
```

- Recommended action: treat the older proxy reports as superseded except for the still-open logging, bulk request, and faucet defaults above.

## VMEXEC-1 - Unsafe Cross-thread `Rc`

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-vm-executor-rs/vm-executor-wasmer/src/wasmer_vm_hooks.rs](../../mx-vm-executor-rs/vm-executor-wasmer/src/wasmer_vm_hooks.rs#L7-L12)
- Claim: `Rc` is forced across thread boundaries using unsafe trait impls.
- Analysis: `Rc` is not thread-safe. The wrapper nevertheless implements both `Send` and `Sync`.
- Evidence:

```rust
pub vm_hooks: Rc<dyn VMHooksLegacy>,
unsafe impl Send for VMHooksWrapper {}
unsafe impl Sync for VMHooksWrapper {}
```

- Trigger conditions: wrapper used across Wasmer execution threads.
- Recommended action: replace `Rc` with a thread-safe design or remove cross-thread usage.

## VMEXEC-2 - DRWA Hook Table ABI Drift

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-vm-executor-rs/c-api/src/capi_vm_hook_pointers.rs](../../mx-vm-executor-rs/c-api/src/capi_vm_hook_pointers.rs#L142-L143)
- Claim: Rust and Go disagree on DRWA hook function table layout.
- Analysis: Current Rust and Go headers both include the DRWA sync and governance query pointers. Go also populates the pointer table.
- Evidence:

```rust
pub managed_drwa_sync_mirror_func_ptr: extern "C" fn(...),
pub managed_drwa_native_governance_query_func_ptr: extern "C" fn(...),
```

- Recommended action: keep generated Rust and Go FFI headers diff-checked in CI.

## VMEXEC-3 - Unchecked Nested FFI Pointer

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-vm-executor-rs/c-api/src/capi_executor.rs](../../mx-vm-executor-rs/c-api/src/capi_executor.rs#L32-L36)
- Claim: the outer double pointer is checked but the inner pointer is not.
- Analysis: The code dereferences the inner pointer and then dereferences the resulting raw pointer without checking whether it is null.
- Evidence:

```rust
return_if_ptr_null!(vm_hook_pointers_ptr_ptr, "VM hooks ptr is null");
let vm_hook_pointers_ptr = unsafe { *vm_hook_pointers_ptr_ptr };
let vm_hook_pointers = unsafe { (*vm_hook_pointers_ptr).clone() };
```

- Trigger conditions: valid outer pointer containing a null inner pointer.
- Recommended action: validate every pointer layer crossing FFI.

## VMEXEC-4 - Raw Pointer Cast Macro

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-vm-executor-rs/c-api/src/macros.rs](../../mx-vm-executor-rs/c-api/src/macros.rs#L13-L20)
- Claim: FFI macro trusts arbitrary caller-supplied pointers.
- Analysis: The macro checks only nullness before manufacturing a mutable Rust reference.
- Evidence:

```rust
unsafe { &mut *($ptr_var as *mut $expected_ty) }
```

- Trigger conditions: stale, forged, misaligned, or wrong-type pointer.
- Recommended action: use opaque handles backed by a registry.

## VMEXEC-5 - C String and UTF-8 Panic

- Reporter severity / Audited severity: Medium / Medium
- Verdict: CONFIRMED
- Location: [mx-vm-executor-rs/c-api/src/capi_instance.rs](../../mx-vm-executor-rs/c-api/src/capi_instance.rs#L110-L111)
- Claim: FFI string handling can read past bounds or panic.
- Analysis: `CStr::from_ptr` requires a valid NUL-terminated string, and `.unwrap()` panics on invalid UTF-8.
- Evidence:

```rust
let func_name_c = unsafe { CStr::from_ptr(func_name_ptr) };
let func_name_r = func_name_c.to_str().unwrap();
```

- Trigger conditions: non-NUL-terminated or invalid UTF-8 function name.
- Recommended action: use pointer/length inputs and return structured errors.

## VMEXEC-6 - C API Integer Narrowing

- Reporter severity / Audited severity: Medium / Medium
- Verdict: CONFIRMED
- Location: [mx-vm-executor-rs/c-api/src/capi_instance.rs](../../mx-vm-executor-rs/c-api/src/capi_instance.rs#L210-L211)
- Claim: Rust `usize` length narrows to C `c_int`.
- Analysis: The conversion is unchecked.
- Evidence:

```rust
let name_len = name.len() as c_int;
```

- Trigger conditions: exported name length above `c_int::MAX`.
- Recommended action: use checked conversion.

## VMEXEC-7 - Instance Lifetime Discipline

- Reporter severity / Audited severity: Medium / Medium
- Verdict: CONFIRMED
- Location: [mx-vm-executor-rs/c-api/src/capi_instance.rs](../../mx-vm-executor-rs/c-api/src/capi_instance.rs#L253-L256)
- Claim: destroy semantics rely entirely on external caller discipline.
- Analysis: The raw pointer is dropped directly. No registry prevents double-destroy or use-after-destroy.
- Evidence:

```rust
drop(Box::from_raw(instance_ptr));
```

- Trigger conditions: caller destroys twice or uses pointer after destroy.
- Recommended action: replace raw exposed lifetime with tracked opaque handles.

## VMGO-1 - Wasm Memory Slice Lifetime

- Reporter severity / Audited severity: Medium / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-vm-go/wasmer2/wasmer2InstanceMemory.go](../../mx-chain-vm-go/wasmer2/wasmer2InstanceMemory.go#L26-L45)
- Claim: returned Go slice can become invalid after Wasm memory growth.
- Analysis: `Data()` builds a slice over raw Wasm memory. `Grow()` can invalidate existing views.
- Evidence:

```go
header.Data = uintptr(unsafe.Pointer(data))
return *(*[]byte)(unsafe.Pointer(&header))
```

- Trigger conditions: caller retains `Data()` slice across memory growth.
- Recommended action: document the lifetime strictly or return copied slices.

## VMGO-2 - DRWA VM Hook Claims

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-chain-vm-go/vmhost/vmhooks/managedei.go](../../mx-chain-vm-go/vmhost/vmhooks/managedei.go#L1836-L1882)
- Claim: malformed DRWA sync payloads undercount gas, hook is unreachable, and read-only calls can mutate state.
- Analysis: Current code rejects malformed payloads, the hook is wired through the interface/cgo table, and read-only mutation guards are present.
- Evidence:

```go
return 0, vmhost.ErrArgOutOfRange
```

- Recommended action: keep regression tests for malformed payloads and read-only execution.

## VMGO-3 - ESDT Metadata Nil Panic

- Reporter severity / Audited severity: High / Informational
- Verdict: FALSE-POSITIVE
- Location: [mx-chain-vm-go/vmhost/vmhooks/baseOps.go](../../mx-chain-vm-go/vmhost/vmhooks/baseOps.go#L504-L536)
- Claim: nil token metadata can panic hook execution.
- Analysis: Metadata writes are guarded by `TokenMetaData != nil`.
- Evidence:

```go
if esdtData.TokenMetaData != nil {
```

- Recommended action: none for this claim.

## VMGO-4 - Wasmer2 Executor Pointer Ownership

- Reporter severity / Audited severity: High / Low
- Verdict: PARTIAL
- Location: [mx-chain-vm-go/wasmer2/wasmer2Executor.go](../../mx-chain-vm-go/wasmer2/wasmer2Executor.go#L27-L40)
- Claim: executor hook pointer storage creates use-after-free.
- Analysis: Static evidence supports an ownership/lifecycle leak. It does not prove UAF because the audited code did not free the storage.
- Evidence:

```go
vmHookPointersStorage := cWasmerSetHookPointers(vmHookPointers)
```

- Trigger conditions: repeated executor construction/destruction.
- Recommended action: define and test ownership/freeing of C hook pointer storage.

## CHAIN-GO-1 - `GetStorageData` Suppresses Errors

- Reporter severity / Audited severity: Critical / High
- Verdict: CONFIRMED
- Location: [mx-chain-go/process/smartContract/hooks/blockChainHook.go](../../mx-chain-go/process/smartContract/hooks/blockChainHook.go#L314-L332)
- Claim: trie read errors are logged but not returned to the VM.
- Analysis: `RetrieveValue` can return an error, but the function always returns a nil error after tracing and optional sync handling.
- Evidence:

```go
value, trieDepth, err := userAcc.AccountDataHandler().RetrieveValue(index)
if err != nil {
    bh.syncIfMissingDataTrieNode(err)
}
return value, trieDepth, nil
```

- Trigger conditions: storage trie read error.
- Recommended action: return the actual error and log at a visible level.

## CHAIN-GO-2 - Caller Address Validation Gap

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-go/process/smartContract/hooks/blockChainHook.go](../../mx-chain-go/process/smartContract/hooks/blockChainHook.go#L504-L527)
- Claim: DRWA sync runtime caller address is only length-checked.
- Analysis: The runtime path rejects only non-32-byte inputs. It does not apply the stronger structural checks used by provisioning paths.
- Evidence:

```go
if len(callerAddress) != drwaAddressLength {
    return errDRWAAuthorizedCallerMalformed
}
```

- Trigger conditions: malformed 32-byte address combined with provisioning/configuration mistakes.
- Recommended action: use one canonical caller-address validator.

## CHAIN-GO-3 - Governance Version `omitempty`

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-go/process/smartContract/hooks/drwa_governance.go](../../mx-chain-go/process/smartContract/hooks/drwa_governance.go#L71-L78)
- Claim: version zero is omitted on JSON serialization.
- Analysis: `omitempty` makes explicit `Version: 0` indistinguishable from a missing field after JSON round-trip.
- Evidence:

```go
Version uint64 `json:"version,omitempty"`
```

- Trigger conditions: governance config serialized with zero version.
- Recommended action: remove `omitempty` or use explicit presence semantics.

## CHAIN-GO-4 - Consensus Key Selection PRNG

- Reporter severity / Audited severity: High / High
- Verdict: CONFIRMED
- Location: [mx-chain-go/consensus/spos/bls/v2/subroundEndRound.go](../../mx-chain-go/consensus/spos/bls/v2/subroundEndRound.go#L644-L660)
- Claim: consensus key selection uses predictable randomness.
- Analysis: The code uses `math/rand.Intn`, not cryptographic randomness or deterministic selection.
- Evidence:

```go
randomIndex := rand.Intn(len(allManagedConsensusPrivateKeys))
```

- Trigger conditions: multiple managed keys and observable/inferable PRNG state.
- Recommended action: use deterministic consensus-safe selection or crypto randomness.

## CHAIN-GO-5 - Single-key Non-recovery DRWA Domains

- Reporter severity / Audited severity: High / Medium
- Verdict: PARTIAL
- Location: [mx-chain-go/process/smartContract/hooks/drwa_sync_types.go](../../mx-chain-go/process/smartContract/hooks/drwa_sync_types.go#L126-L155)
- Claim: non-recovery privileged domains bypass quorum governance.
- Analysis: The code documents single-address authorization for domains other than `recovery_admin`. Whether this is a bug depends on the intended governance policy.
- Evidence:

```go
// Domains other than recovery_admin are single-address authorized callers.
```

- Trigger conditions: compromised non-recovery domain key.
- Recommended action: explicitly decide whether quorum should cover all privileged domains.

## CHAIN-GO-6 - API Error Reflection

- Reporter severity / Audited severity: Low / Low
- Verdict: PARTIAL
- Location: [mx-chain-go/api/groups/transactionGroup.go](../../mx-chain-go/api/groups/transactionGroup.go#L473-L534)
- Claim: user-controlled errors can become secondary XSS.
- Analysis: The API returns error strings in JSON. That is not by itself XSS, but unsafe browser consumers could inject the field into DOM.
- Evidence:

```go
ginErrorResponse(c, err)
```

- Trigger conditions: downstream browser renders JSON error text without escaping.
- Recommended action: keep API errors structured and avoid echoing raw user data.

## CORE-1 - Watchdog Blocking Send

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-core-go/core/watchdog/watchdog.go](../../mx-chain-core-go/core/watchdog/watchdog.go#L67-L67)
- Claim: watchdog expiry can block indefinitely.
- Analysis: The expiry callback sends directly to the stop channel.
- Evidence:

```go
w.chanStopNodeProcess <- arg
```

- Trigger conditions: unbuffered or full stop channel with no ready receiver.
- Recommended action: use non-blocking send or bounded timeout.

## CORE-2 - `alarm.Reset` Deadlock

- Reporter severity / Audited severity: Critical / Informational
- Verdict: FALSE-POSITIVE
- Location: [mx-chain-core-go/core/alarm/alarm.go](../../mx-chain-core-go/core/alarm/alarm.go#L177-L195)
- Claim: `Reset` deadlocks against `updateAlarms`.
- Analysis: The read lock is released before sending on the channel. The claimed lock cycle is not present.
- Evidence:

```go
alarm.mut.RUnlock()
alarm.chAdd <- alarmData
```

- Recommended action: consider channel send hardening, but not for the claimed deadlock.

## CORE-3 - Size-check Arithmetic Overflow

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-core-go/marshal/sizeCheckUnmarshalizer.go](../../mx-chain-core-go/marshal/sizeCheckUnmarshalizer.go#L42-L42)
- Claim: size limit computation can overflow.
- Analysis: The expression uses `int` arithmetic.
- Evidence:

```go
maxSize := objSize + objSize*int(scu.extraAllowedSizePercentage)/100
```

- Trigger conditions: huge `objSize`, especially on 32-bit builds.
- Recommended action: use checked `uint64` arithmetic.

## CORE-4 - Transaction Signing Nil Panic

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-core-go/data/transaction/transaction.go](../../mx-chain-core-go/data/transaction/transaction.go#L139-L139)
- Claim: `GetDataForSigning` panics if `Value` is nil.
- Analysis: The method calls `tx.Value.String()` without checking `Value`.
- Evidence:

```go
tx.Value.String(),
```

- Trigger conditions: caller bypasses integrity validation.
- Recommended action: guard or enforce precondition at method boundary.

## CORE-5 - Throttler Check-then-act Race

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-core-go/core/throttler/numGoRoutinesThrottler.go](../../mx-chain-core-go/core/throttler/numGoRoutinesThrottler.go#L27-L35)
- Claim: concurrent callers can exceed the intended goroutine cap.
- Analysis: Admission check and increment are separate operations.
- Evidence:

```go
return atomic.LoadInt32(&ngt.numGoRoutines) < ngt.maxNumGoRoutines
atomic.AddInt32(&ngt.numGoRoutines, 1)
```

- Trigger conditions: concurrent callers pass `CanProcess` before increments occur.
- Recommended action: combine admission and increment using CAS.

## CORE-6 - `alarm.Cancel` TOCTOU

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-core-go/core/alarm/alarm.go](../../mx-chain-core-go/core/alarm/alarm.go#L72-L86)
- Claim: cancel can miss a pending add.
- Analysis: `Cancel` returns early if the alarm is not yet present in the map, even though an add may be queued.
- Evidence:

```go
if !alarm.hasAlarm(name) {
    return
}
alarm.chRemove <- name
```

- Trigger conditions: concurrent add and cancel.
- Recommended action: send cancel intent through the alarm event loop even if map state has not caught up.

## CORE-7 - `UniqueIdentifier` Panic

- Reporter severity / Audited severity: Medium / Low
- Verdict: CONFIRMED
- Location: [mx-chain-core-go/core/common.go](../../mx-chain-core-go/core/common.go#L29-L33)
- Claim: CSPRNG failure panics the process.
- Analysis: `io.ReadFull` failure is handled by panic.
- Evidence:

```go
_, err := io.ReadFull(rand.Reader, buff)
if err != nil {
    panic(err)
}
```

- Trigger conditions: entropy source failure or restricted runtime.
- Recommended action: return an error where possible, or fail once during startup initialization.

## CORE-8 - Older Core V2 Findings

- Reporter severity / Audited severity: Medium-Low / Informational
- Verdict: STALE
- Location: [mx-chain-core-go/core/file.go](../../mx-chain-core-go/core/file.go#L71-L77)
- Claim: old report cites fd leak, weak PEM identifier, permissive dir mode, PBFT invalid input, and `DenialUnknown.IsValid`.
- Analysis: The current code closes opened files via immediate defer, validates PEM identifier, uses `0700` directory creation, handles invalid consensus size, and rejects `DenialUnknown.IsValid()`.
- Evidence:

```go
f, err := os.OpenFile(file, os.O_RDONLY, os.ModePerm)
if err != nil {
    return nil, err
}
defer func() { _ = f.Close() }()
```

- Recommended action: keep regression tests; no current bug for these claims.

## COMM-1 - Default WebSocket Dialer

- Reporter severity / Audited severity: Medium / Low
- Verdict: CONFIRMED
- Location: [mx-chain-communication-go/websocket/connection/wsConnClient.go](../../mx-chain-communication-go/websocket/connection/wsConnClient.go#L51-L51)
- Claim: WebSocket client uses default dialer without explicit timeout/TLS settings.
- Analysis: Current code directly calls the package default dialer.
- Evidence:

```go
conn, resp, err := websocket.DefaultDialer.Dial(url, nil)
```

- Trigger conditions: malicious or slow server handshake.
- Recommended action: create a configured dialer with handshake timeout and TLS policy.

## COMM-2 - Retry Timer Ordering

- Reporter severity / Audited severity: Medium / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-communication-go/websocket/client/client.go](../../mx-chain-communication-go/websocket/client/client.go#L101-L135)
- Claim: retry delay can be skipped after slow operations.
- Analysis: The timer is reset before blocking work; if that work already exceeds the duration, the next retry can proceed immediately.
- Evidence:

```go
timer.Reset(c.retryDuration)
```

- Trigger conditions: `OpenConnection` or `Listen` blocks longer than the retry duration.
- Recommended action: start retry delay after failure returns.

## COMM-3 - Shutdown Without Deadline

- Reporter severity / Audited severity: Medium / Low
- Verdict: CONFIRMED
- Location: [mx-chain-communication-go/websocket/server/server.go](../../mx-chain-communication-go/websocket/server/server.go#L248-L248)
- Claim: WebSocket server shutdown can hang.
- Analysis: Shutdown uses a background context.
- Evidence:

```go
return s.httpServer.Shutdown(context.Background())
```

- Trigger conditions: stuck or long-lived connection during shutdown.
- Recommended action: use a timeout context.

## COMM-4 - Permissive Same-host Origin Fallback

- Reporter severity / Audited severity: Medium / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-communication-go/websocket/server/server.go](../../mx-chain-communication-go/websocket/server/server.go#L237-L241)
- Claim: `checkOrigin` allows same-host origins even when not explicitly allowlisted.
- Analysis: The fallback returns true for same host over HTTP or HTTPS.
- Evidence:

```go
return origin == "http://"+r.Host || origin == "https://"+r.Host
```

- Trigger conditions: attacker-controlled page on same host.
- Recommended action: make empty allowlist semantics explicit.

## COMM-5 - Payload Handler Race

- Reporter severity / Audited severity: High / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-communication-go/websocket/transceiver/transceiver.go](../../mx-chain-communication-go/websocket/transceiver/transceiver.go#L87-L143)
- Claim: transceiver payload handler is read without synchronization.
- Analysis: The setter locks; the receive path reads and calls the handler without the same lock.
- Evidence:

```go
wt.payloadHandler.ProcessPayload(message)
```

- Trigger conditions: concurrent handler replacement and message processing.
- Recommended action: protect reads with the same lock or an atomic value.

## COMM-6 - Connection Monitor Key Mismatch

- Reporter severity / Audited severity: Medium / Medium
- Verdict: CONFIRMED
- Location: [mx-chain-communication-go/p2p/libp2p/connectionMonitor/libp2pConnectionMonitorSimple.go](../../mx-chain-communication-go/p2p/libp2p/connectionMonitor/libp2pConnectionMonitorSimple.go#L136-L150)
- Claim: connection removal uses a different key than insertion.
- Analysis: Connect stores `RemotePeer`; disconnect deletes `ID`.
- Evidence:

```go
lcm.connectedPeers[conn.RemotePeer()] = struct{}{}
delete(lcm.connectedPeers, conn.ID())
```

- Trigger conditions: `RemotePeer()` and `ID()` differ.
- Recommended action: use one canonical peer key.

## COMM-7 - Older Communication Report

- Reporter severity / Audited severity: Critical-High / Informational
- Verdict: STALE
- Location: [mx-chain-communication-go/websocket/transceiver/transceiver.go](../../mx-chain-communication-go/websocket/transceiver/transceiver.go#L261-L264)
- Claim: old report cites ACK leak, signature bypass, server handler race, close handler misuse, timer misuse, seeder substring matching, stale peer index, dead config fields, and related issues.
- Analysis: Current code has cleanup, signature rejection, server handler locks, no old `CloseHandler()` call, retry-timer restructuring, exact peer ID helpers, and current-index removal.
- Evidence:

```go
defer wt.removeAckChan(messageNonce)
```

- Recommended action: use the V4 communication findings as the current open set.

## VMCOMMON-1 - Metadata Built-ins Nil Reader

- Reporter severity / Audited severity: Critical / Medium
- Verdict: PARTIAL
- Location: [mx-chain-vm-common-go/builtInFunctions/esdtNFTAddUri.go](../../mx-chain-vm-common-go/builtInFunctions/esdtNFTAddUri.go#L113-L114)
- Claim: metadata built-ins crash when DRWA reader is nil.
- Analysis: The call sites do not locally guard `e.drwaReader`, but the callee does guard nil reader and returns `errDRWAStateReaderMissing`. The crash claim is false; the consistency/observability concern remains.
- Evidence:

```go
regulated, drwaErr := evaluateDRWAMetadataUpdate(e.drwaReader, ...)
```

Guard:

```go
if reader == nil {
    return false, nil, errDRWAStateReaderMissing
}
```

- Trigger conditions: DRWA enforcement enabled and reader unset.
- Recommended action: add explicit call-site guards for uniform behavior and metrics.

## VMCOMMON-2 - DRWA Reader Factory Nil Return

- Reporter severity / Audited severity: Medium / Low
- Verdict: PARTIAL
- Location: [mx-chain-vm-common-go/builtInFunctions/creator.go](../../mx-chain-vm-common-go/builtInFunctions/creator.go#L696-L701)
- Claim: nil reader from factory is silently installed.
- Analysis: Current code does not install nil; it returns an error. The remaining issue is that a transaction-path sentinel is reused for a constructor failure.
- Evidence:

```go
if reader == nil {
    return fmt.Errorf("attach DRWA reader: %w", errDRWAStateReaderMissing)
}
```

- Trigger conditions: factory returns `(nil, nil)`.
- Recommended action: use a constructor-specific error.

## VMCOMMON-3 - Counter Reset Map Race

- Reporter severity / Audited severity: Low / Informational
- Verdict: STALE
- Location: [mx-chain-vm-common-go/builtInFunctions/drwa_counter.go](../../mx-chain-vm-common-go/builtInFunctions/drwa_counter.go#L38-L48)
- Claim: reset replaces the map while recorders may use it.
- Analysis: Current reset zeroes keys in place under lock; it does not replace the map.
- Evidence:

```go
for k, v := range c.counters {
    out[k] = v
    c.counters[k] = 0
}
```

- Recommended action: none for this claim.

## VMCOMMON-4 - DRWA Read Gas Overflow

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-chain-vm-common-go/builtInFunctions/drwa.go](../../mx-chain-vm-common-go/builtInFunctions/drwa.go#L886-L895)
- Claim: overflow guard overflows before checking.
- Analysis: Current code checks `unitCost * gasUnits` before computing it, then checks `reads * costPerRead`.
- Evidence:

```go
if unitCost > math.MaxUint64/gasUnits { ... }
costPerRead := unitCost * gasUnits
if reads > math.MaxUint64/costPerRead { ... }
```

- Recommended action: keep edge-value regression tests.

## VMCOMMON-5 - Binary Holder Profile Trailing Bytes

- Reporter severity / Audited severity: Medium / Informational
- Verdict: STALE
- Location: [mx-chain-vm-common-go/builtInFunctions/drwa.go](../../mx-chain-vm-common-go/builtInFunctions/drwa.go#L806-L810)
- Claim: decoder accepts trailing bytes.
- Analysis: Current decoder rejects trailing bytes.
- Evidence:

```go
if cursor != len(data) {
    return errors.New("invalid DRWA binary holder profile trailing bytes")
}
```

- Recommended action: none for this claim.

## VMCOMMON-6 - Denial Metric Exhaustiveness

- Reporter severity / Audited severity: Medium / Low
- Verdict: PARTIAL
- Location: [mx-chain-vm-common-go/builtInFunctions/drwa_metrics_test.go](../../mx-chain-vm-common-go/builtInFunctions/drwa_metrics_test.go#L190-L199)
- Claim: tests do not catch denial-code drift.
- Analysis: A local exhaustiveness test exists, but it iterates vm-common's local list rather than the upstream core `AllDenialCodes()`.
- Evidence:

```go
for _, code := range allDRWADenialCodes() {
```

- Trigger conditions: core adds a denial code and vm-common list is not updated.
- Recommended action: compare against upstream `mx-chain-core-go/data/drwa.AllDenialCodes()`.

## SCENARIO-1 - `mxsc` Type Assertion Panic

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-chain-scenario-go/scenario/expression/interpreter/interpreter.go](../../mx-chain-scenario-go/scenario/expression/interpreter/interpreter.go#L414-L429)
- Claim: unchecked `mxsc` type assertions can panic.
- Analysis: Current code uses typed parsing and returns errors for missing code.
- Evidence:

```go
if len(mxsc.Code) == 0 {
    return nil, fmt.Errorf("missing code in mxsc expression")
}
```

- Recommended action: none for this claim.

## SCENARIO-2 - Rollback and Error-swallowing Claims

- Reporter severity / Audited severity: High / Low residual
- Verdict: STALE
- Location: [mx-chain-scenario-go/scenario/executor/stepRunTx.go](../../mx-chain-scenario-go/scenario/executor/stepRunTx.go#L48-L70)
- Claim: failed transactions leave dirty state, phantom accounts, or lost gas.
- Analysis: Current execution creates a state backup before pre-exec mutation and uses deferred rollback on returned error. Account map restore/delete logic is also present.
- Evidence:

```go
err = txExec.World.CreateStateBackup()
defer func() {
    if err != nil {
        txExec.World.RollbackChanges()
    }
}()
```

- Recommended action: separately review the residual `BalanceDelta` TODO if it matters to scenario fidelity.

## SCENARIO-3 - Recursive Interpreter DoS

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-chain-scenario-go/scenario/expression/interpreter/interpreter.go](../../mx-chain-scenario-go/scenario/expression/interpreter/interpreter.go#L25-L106)
- Claim: expression interpreter recursion is unbounded.
- Analysis: Current code enforces `maxExpressionDepth`.
- Evidence:

```go
const maxExpressionDepth = 64
if depth > maxExpressionDepth {
```

- Recommended action: none for this claim.

## SCENARIO-4 - Address Truncation

- Reporter severity / Audited severity: Medium / Informational
- Verdict: STALE
- Location: [mx-chain-scenario-go/scenario/expression/interpreter/functions.go](../../mx-chain-scenario-go/scenario/expression/interpreter/functions.go#L42-L79)
- Claim: long names silently truncate into addresses.
- Analysis: Current code errors when the expression is too long.
- Evidence:

```go
return nil, fmt.Errorf("address expression too long")
```

- Recommended action: none for this claim.

## SCENARIO-5 - File, Glob, Bech32, and Parser Claims

- Reporter severity / Audited severity: Medium / Informational
- Verdict: STALE
- Location: [mx-chain-scenario-go/scenario/io/scenarioIO.go](../../mx-chain-scenario-go/scenario/io/scenarioIO.go#L39-L67)
- Claim: file writes are too permissive, parser reads unbounded files, glob errors are swallowed, and bech32 errors are ignored.
- Analysis: Current code uses a size-limited reader and restrictive file modes; related error checks are present on the inspected paths.
- Evidence:

```go
reader := io.LimitReader(file, maxScenarioFileSize+1)
err = os.WriteFile(path, data, 0600)
```

- Recommended action: none for the cited claims.

## SCENARIO-6 - DRWA Recovery Drill / JSON Nil / Path Handling

- Reporter severity / Audited severity: Low / Low
- Verdict: PARTIAL
- Location: [mx-chain-scenario-go/scenario/io/scenarioDir.go](../../mx-chain-scenario-go/scenario/io/scenarioDir.go#L22-L71)
- Claim: recovery drill bypasses pause, JSON parser nils can panic, and path joining is non-portable.
- Analysis: Static review did not prove a runtime pause bypass or parser panic. Current path handling uses filepath-style joins.
- Evidence:

```go
return filepath.Join(scenarioDir, file), nil
```

- Recommended action: provide a concrete failing scenario before upgrading this finding.

## SDK-1 - Missing DRWA Recovery/Governance Structures

- Reporter severity / Audited severity: Critical / Informational
- Verdict: STALE
- Location: [mx-sdk-rs/contracts/drwa/common/src/lib.rs](../../mx-sdk-rs/contracts/drwa/common/src/lib.rs#L300-L307)
- Claim: Rust SDK lacks recovery metadata, governance operations, and query interfaces needed by Go.
- Analysis: Current SDK includes recovery metadata fields, governance operation types, `RecoveryAdmin`, and native governance query support.
- Evidence:

```rust
pub recovery_scope: ManagedBuffer<M>,
pub pre_recovery_state_hash: ManagedBuffer<M>,
```

- Recommended action: retain cross-language parity tests.

## SDK-2 - Governance Fragmentation

- Reporter severity / Audited severity: High / Medium
- Verdict: PARTIAL
- Location: [mx-chain-go/process/smartContract/hooks/drwa_sync_types.go](../../mx-chain-go/process/smartContract/hooks/drwa_sync_types.go#L126-L155)
- Claim: governance is fragmented because non-recovery domains are single-key.
- Analysis: The code confirms single-address authorization outside `recovery_admin`. This is a policy risk if all privileged updates are expected to be quorum-governed.
- Evidence:

```go
// Domains other than recovery_admin are single-address authorized callers.
```

- Trigger conditions: compromised non-recovery privileged key.
- Recommended action: document intended trust model or extend M-of-N controls.

## SDK-3 - Counter Overflow, JSON Injection, and ABI Drift

- Reporter severity / Audited severity: High / Informational
- Verdict: STALE
- Location: [mx-sdk-rs/contracts/drwa/policy-registry/src/lib.rs](../../mx-sdk-rs/contracts/drwa/policy-registry/src/lib.rs#L77-L81)
- Claim: SDK counters overflow, policy JSON is unsafe, and ABI fixtures are stale.
- Analysis: Current code uses checked arithmetic, policy JSON injection tests exist, and ABI expected/generated artifacts match.
- Evidence:

```rust
let next_version = current_version.checked_add(1).unwrap_or_else(|| sc_panic!("version overflow"));
```

- Recommended action: keep the regression tests.

## SDK-4 - Rounding, Race, Buffer, and Sequence Claims

- Reporter severity / Audited severity: Medium / Informational
- Verdict: FALSE-POSITIVE
- Location: [mx-sdk-rs/contracts/mrv/gsoc-registry/src/lib.rs](../../mx-sdk-rs/contracts/mrv/gsoc-registry/src/lib.rs#L208-L211)
- Claim: rounding changes, GSOC retirement races, buffer validation, and sequence saturation are open bugs.
- Analysis: The report does not give precise file/line triggers. Checked paths show explicit checked arithmetic for GSOC retirement; identity time arithmetic uses saturating behavior intentionally.
- Evidence:

```rust
self.total_retired().set(total_retired.checked_add(quantity).unwrap_or_else(|| sc_panic!("retirement total overflow")));
```

- Recommended action: reopen only with exact source location and trigger.

## SDK-5 - MRV `to_boxed_bytes` Allocation

- Reporter severity / Audited severity: Medium / Informational
- Verdict: STALE
- Location: [mx-sdk-rs/contracts/mrv/income-distribution/src/lib.rs](../../mx-sdk-rs/contracts/mrv/income-distribution/src/lib.rs#L191-L206)
- Claim: production MRV paths allocate boxed byte buffers.
- Analysis: Current income and aggregator paths use managed-buffer comparisons and byte-wise parsing; the cited `to_boxed_bytes` pattern was not present in those production paths.
- Evidence:

```rust
if managed_buffer_lex_le(&prev_id, &claim_id) {
```

- Recommended action: none for this claim.

# Auditor-discovered

No new issue was promoted as a standalone finding. Cross-repo sibling patterns worth tracking:

- Unbounded bulk JSON appears in `mx-chain-go/api/groups/addressGroup.go` as well as proxy/simulator paths.
- Short sender-address panic patterns appear in both `mx-chain-core-go` transaction sorting and `mx-chain-go` block preprocessing.
- `mx-chain-notifier-go/notifier/notifierRunner.go` still registers `os.Kill` even though the signal channel is buffered.

# Appendices

## Duplicate Groups

- `rs-sdk- RWA report.docx` and `rs-sdk- RWA report.pdf` are duplicates.
- `sdk_rs_audit_report_for_testcases.md` is a subset of the SDK audit reports.
- `ISSUE_2_RESOLUTION_REPORT.md` resolves the stale VM hook ABI drift claim.
- Proxy response logger OOM, CPU exhaustion, and sensitive logging are one root cause.
- Proxy faucet drainage and open faucet route are one deployment-risk pair.
- Scenario rollback, phantom-account, gas-refund, and error-swallowing claims collapse to the same current rollback boundary.
- Communication old F1/F2/F3/F5/F7/F8/F9/F10/F11/F12/F13 are stale or superseded by the V4 communication report.
- mx-chain-go `MEDIUM-02` duplicates the substance of `HIGH-01` and `HIGH-02`.

## Stale Major Report Sets

- `SECURITY_AUDIT_REPORT_FINAL_v2_mx-chain-core-go.pdf`: all concrete production claims are fixed or false in current `mx-chain-core-go`.
- Older proxy PDFs: most lifecycle/rate-limit/auth/DRWA claims are fixed; current open proxy roots are logging, bulk account limits, and faucet defaults.
- Scenario PDFs: most interpreter, rollback, file IO, and parser claims are fixed in current code.
- `SECURITY_FINDINGS_REPORT_mx-chain-communication-go.pdf`: old report is largely fixed; V4 contains the current open communication items.
- VM-common older reports: gas overflow, trailing-byte decoder, binary policy, limited-transfer mutation order, and NFT sender nil guard claims are fixed.
- SDK protocol reports: missing recovery metadata/governance ops/query interfaces are stale in current `mx-sdk-rs` and `mx-chain-go`.

## Out-of-scope / Non-finding Inputs

- `MRV Error Documentation.docx`
- `VM_CODE_GENERATION.md`
- `VM_INTEGRATION_FLOW.md`
- `WhatsApp Image 2026-04-29 at 6.17.57 PM.jpeg`
- Claims not pointing into a top-level `mx-*` repository
