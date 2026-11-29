# CDHMAS Lifecycle and Concurrency Maintenance

## 1. Overview

This document describes the lifecycle and concurrency maintenance
implemented in the CDHMAS codebase.

The work addresses event delivery, subscriber lifecycle management,
campaign execution, agent shutdown, runtime-manager coordination, and
planner cleanup.

The objective is to improve predictable startup and shutdown behavior,
prevent event-consumer leaks, make queue overflow observable, and
provide automated regression coverage without redesigning the existing
architecture.

This document describes the implementation on branch
`agent/lifecycle-maintenance`. It is complementary to, and does not
replace, the approved
`CDHMAS_Lifecycle_and_Concurrency_Implementation_Specification_v0.3.md`.

## 2. Implementation Scope

The maintenance was organized into six stages:

  -----------------------------------------------------------------------
  Stage                   Area                    Implementation
  ----------------------- ----------------------- -----------------------
  E1                      Event bus and hierarchy Bounded subscriber
                                                  queues, overflow
                                                  reporting,
                                                  publication-error
                                                  propagation

  E2                      Reorganization          Explicit subscription
                          subscriber              lifecycle,
                                                  cancellation, draining,
                                                  and worker termination

  E3                      Gateway forwarder       Controlled shutdown and
                                                  draining of accepted
                                                  events

  E4                      Campaign execution      Mission-specific event
                                                  matching, timeout
                                                  handling, and
                                                  subscription cleanup

  E5                      Agents and runtime      Safe agent lifecycle,
                          manager                 manager shutdown, and
                                                  planner integration

  E6                      Verification            Regression tests, race
                                                  detection, formatting,
                                                  and static analysis
  -----------------------------------------------------------------------

The implementation preserves the existing organizational architecture
and does not activate the dormant organization-intelligence subscriber.

## 3. Event Bus

### 3.1 Subscriber queues

The event bus uses independent bounded queues for subscribers.

-   Default subscriber queue capacity: **200 events**.
-   Queue insertion is non-blocking.
-   Queue overflow is reported through `ErrSubscriberQueueFull`.
-   A full subscriber queue does not prevent the bus from attempting
    delivery to other subscribers.
-   Event sequence ordering is preserved for each subscriber.

The capacity of 200 is a provisional operational default. It has not
been established as an experimentally optimal capacity.

### 3.2 Publication errors

`Publish(e Event)` returns an error when one or more subscriber queues
cannot accept an event.

Errors from multiple subscribers are joined, allowing callers to inspect
the publication failure while retaining visibility into other delivery
failures.

Critical publication paths in the hierarchy and reorganization service
propagate relevant publication errors.

Some existing publication call sites elsewhere in the system remain
best-effort and do not propagate errors. See Section 9.

### 3.3 Subscription lifecycle

The subscription API provides:

-   `C()` to access the subscriber event channel.
-   `Unsubscribe()` to stop further delivery.
-   `UnsubscribeAndWait()` to synchronize unsubscription with
    publication.

After `UnsubscribeAndWait()` returns, no additional events can be
enqueued for that subscription.

This operation does not wait for application-level processing of events
already accepted into the queue. Those buffered events remain available
to the consumer.

The event bus does not close consumer-facing channels.

## 4. Subscriber and Forwarder Lifecycle

### 4.1 Reorganization subscriber

The reorganization subscriber supports explicit startup and shutdown.

-   `Start()` is idempotent.
-   A stopped subscriber cannot be restarted.
-   Only `SituationCreated` and `SituationUpdated` events are handled.
-   `Stop()` prevents further event acceptance, drains previously
    accepted events, and waits for the worker to exit.
-   Concurrent and repeated shutdown calls are supported.
-   Handler errors are reported; automatic retry is not implemented.

The planner retains the subscriber and registers its shutdown for normal
deferred cleanup.

The dormant intelligence subscriber remains inactive.

### 4.2 Gateway forwarder

The gateway forwarder uses a cancellable event subscription and a
managed worker.

-   Shutdown is safe when repeated or called concurrently.
-   Accepted buffered events are drained before worker termination.
-   `Wait()` waits for worker termination but does not initiate
    shutdown.
-   Forwarding errors are logged.
-   Automatic forwarding retries are not implemented.

The existing HTTP publisher behavior was not redesigned as part of this
maintenance.

## 5. Campaign Execution and Timeout Configuration

Campaign execution now returns errors for invalid dependencies, missing
scenarios, event-publication failures, and terminal-event timeouts.

The campaign:

-   Uses a separate subscription for each repetition.
-   Matches terminal events using the corresponding mission ID.
-   Recognizes completion and rejection as terminal outcomes.
-   Removes the repetition subscription when execution terminates or
    fails.
-   Rejects invalid timeout values.

### 5.1 Default timeout

The default campaign terminal-event timeout is:

**600 seconds (10 minutes).**

The timeout can be overridden through the campaign configuration field:

``` yaml
timeout_seconds: 600
```

When omitted, the default is used. Positive values override the default;
negative values and values that cannot be represented as valid durations
are rejected.

### 5.2 Timeout boundary

The timeout starts after the synchronous `RunOnce()` call completes.

Consequently, it bounds the wait for the matching terminal event; it
does **not** impose a time limit on synchronous scenario generation or
publication inside `RunOnce()`.

This distinction is important when interpreting campaign execution
guarantees.

## 6. Agent and Runtime Manager Lifecycle

### 6.1 BaseAgent

BaseAgent now provides explicit, concurrency-safe startup and shutdown
behavior.

-   Repeated `Start()` calls are safe.
-   A stopped agent cannot be restarted.
-   New task assignments are rejected after shutdown begins.
-   Shutdown waits for in-flight assignment operations.
-   Previously accepted tasks are drained before worker termination.
-   Shutdown is safe when called before startup.
-   `Capabilities()` returns a copy rather than exposing the internal
    slice.

The existing task-buffer capacity of 10 is preserved.

### 6.2 Runtime manager

The runtime manager tracks agents created during runtime construction.

-   `Build()` rejects a stopped manager and a nil hierarchy.
-   `Stop()` is idempotent.
-   Shutdown stops and waits for tracked agents.
-   Build and Stop are serialized to prevent lifecycle races.

The manager mutex is held during synchronous runtime construction and
processing. Consequently, a concurrent Stop waits for an in-progress
Build operation to finish.

## 7. Planner Integration

The planner retains references to the runtime manager, reorganization
subscriber, and gateway forwarder so their lifecycles can be managed
explicitly.

Normal deferred cleanup occurs in this order:

1.  Runtime manager shutdown.
2.  Reorganization subscriber shutdown.
3.  Gateway forwarder shutdown.

The campaign error path returns normally so deferred cleanup can
execute.

The planner's existing `log.Fatal` termination paths still bypass
deferred functions because `log.Fatal` terminates the process using
`os.Exit`. This behavior was not comprehensively redesigned.

The startup message for the dormant intelligence subscriber was
corrected to avoid implying that the subscriber is active.

## 8. Verification

The implementation was verified with the following checks.

### Formatting and patch integrity

``` bash
gofmt -w <changed-go-files>
gofmt -l <changed-go-files>
git diff --check
```

### Unit and package tests

``` bash
go test ./... -count=1 -timeout=180s
```

### Race detection

``` bash
go test -race ./... -count=1 -timeout=300s
```

### Static analysis

``` bash
go vet ./...
```

### Verification outcome

The full test suite passed, the full race-enabled test suite passed,
`go vet` completed without diagnostics, and the formatting and
patch-integrity checks passed.

These results establish the outcome of the executed test suite. They do
not establish performance optimality, fault tolerance under every
deployment condition, or correctness of external systems not exercised
by the tests.

## 9. Known Limitations and Deferred Work

The following issues remain outside the completed maintenance scope.

1.  **Remaining best-effort event publications:** Runtime processing now
    propagates errors from `SituationCreated` and `SituationUpdated`
    publication through `Runtime.Process()`. Other publication calls in
    the runtime manager, coordinator, intelligence organization manager,
    lifecycle processing, agent processing, and planner mission setup
    remain unchecked. Queue overflow at those call sites may therefore
    result in an event not being delivered without the originating caller
    handling the failure.

2.  **Campaign timeout boundary:** The campaign timeout does not bound
    synchronous scenario generation or publication performed before
    terminal-event waiting begins.

3.  **Gateway delivery behavior:** Forwarding failures are logged but
    not retried. The HTTP publisher does not treat non-2xx responses as
    errors. The receiving gateway returns HTTP 200 after handing a
    decoded event to its in-memory Hub; this does not confirm WebSocket
    delivery or durable storage. The Hub uses bounded subscriber queues
    and silently skips subscribers whose queues are full.

4.  **Campaign scenario selection:** The current campaign execution path
    selects scenarios through `Generator.RandomScenario()`, which
    randomly selects from the loaded scenario configuration. The
    campaign YAML fields `random_scenarios` and `scenarios` do not
    currently enforce the selection policy.

5.  **Agent assignment reporting:** `BaseAgent.Assign()` silently
    declines assignments after shutdown begins because its existing
    signature does not return an error. Callers do not receive an
    explicit rejection result.

6.  **Fatal planner exits:** Existing `log.Fatal` paths bypass deferred
    cleanup.

7.  **Queue capacity:** The primary event bus capacity of 200 is a
    provisional default, not an empirically optimized value.

8.  **Event durability:** The primary event bus and gateway Hub remain
    in-memory delivery mechanisms. No persistent event storage or
    durable retry mechanism was introduced.

These limitations should be considered during integration and deployment
planning. Addressing them may require a separately scoped change and
additional tests.

## 10. Scope Exclusions

The maintenance did not include:

-   A broad redesign of the CDMAS organizational architecture.
-   Activation of the dormant intelligence subscriber.
-   Changes to simulation models or experiment results.
-   Changes to manuscript content or research claims.
-   Startup or operation of external Fabric infrastructure.
-   Introduction of durable event storage or automatic retry
    infrastructure.

Such work requires separate authorization and validation.

## 11. Repository and Commit Information

| Item | Value |
|---|---|
| Maintenance branch | `agent/lifecycle-maintenance` |
| Baseline commit | `1372018eb1a20a575b1d6e83b7705775ba719f88` |
| Main lifecycle implementation | `6b75887` |
| Additional publication-error correction | `c0ba439` |
| Companion documentation commit | `413800a` |
| Branch status | Local commits; not pushed or merged |

This README is a companion document to the implementation commit. Documentation changes should be committed separately so the implementation history remains identifiable.

---

**Maintenance status:** Implementation and recorded verification completed. Integration and deployment remain separate activities.
