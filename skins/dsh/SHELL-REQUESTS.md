# Shell API Requests for `@piggy/skin-dsh`

The following capabilities are needed from Piggy's shell API to reach full parity with the DSH web GUI without working around the shell in the page.

## 1. Interactive Approval, User-Question & Plan-Review Waterfalls
- **Requested API**: `ShellState.pendingApproval?: ApprovalRequest`, `ShellState.pendingQuestions?: UserQuestionRequest`, `ShellState.pendingPlanReview?: PlanReviewRequest`, plus `shell.replyApproval(id: string, decision: "once" | "always" | "reject"): Promise<void>`, `shell.replyUserQuestions(id: string, answers: Record<string, string[]>): Promise<void>`, `shell.replyPlanReview(id: string, action: "approve" | "discuss"): Promise<void>`.
- **Why**: Upstream replaces the composer card with `ApprovalCard`, `QuestionComposer`, and `PlanReviewPanel` during mid-turn waterfalls. Piggy's `ShellState` currently exposes only `messages` and `streaming`.
- **Blocked rows**: `composer-and-interactions:takeover:approval-composer-takeover-card`, `composer-and-interactions:takeover:ask-user-question-composer-takeover`, `composer-and-interactions:takeover:plan-review-composer-takeover`, `chat-transcript:transcript-node:question-reply-node`.

## 2. Structured Transcript Events, Token Usage & Context Projections
- **Requested API**: Extend `ChatMessage` with optional `kind?: "user" | "steering" | "assistant" | "context" | "trigger" | "command" | "compaction" | "retry" | "error" | "max-tokens"`, `usage?: { inputTokens: number; outputTokens: number; cacheReadTokens?: number; reasoningTokens?: number; durationMs?: number }`, `errorCode?: string`, and add `ShellState.contextBreakdown?: { system: number; tools: number; messages: number; window: number }` and `ShellState.todos?: Array<{ content: string; status: "pending" | "in_progress" | "completed" }>`.
- **Why**: Enables exact rendering of `TurnProcessNodeView`, `TurnUsagePanel`, `ContextMeter` breakdown popover, `TodoPanel` dock, `CompactionNodeView`, `RetryNodeView`, `TurnErrorNodeView`, and `TrajectoryView` token/timing metrics from real harness data.
- **Blocked rows**: `chat-transcript:transcript-node:compaction-and-manual-compaction-rows`, `chat-transcript:transcript-node:model-retry-countdown-row`, `chat-transcript:transcript-node:turn-error-row`, `chat-transcript:transcript-node:turn-max-tokens-notice`, `composer-and-interactions:widget:context-occupancy-meter-popover`, `composer-and-interactions:widget:todo-panel-dock`, `tool-cards-and-trajectory:widget:trajectory-timeline-waterfall`.

## 3. Session Queue/Steer, Rename, Archive & File Attachments
- **Requested API**: `shell.steerRun(runId: string, prompt: string, mode: "queue" | "steer"): Promise<void>`, `shell.renameSession(id: string, title: string): Promise<void>`, `shell.archiveSession(id: string): Promise<void>`, `shell.uploadAttachment(file: File): Promise<{ receiptId: string }>`.
- **Why**: Powers `QueueDock`, mid-turn queue/steer submission, durable session rename/archive, and image/file attachment uploads.
- **Blocked rows**: `composer-and-interactions:widget:queue-dock-edit-steer-remove`, `composer-and-interactions:widget:attachments-rail-upload-and-limits`, `sidebar-workspace:dialog:session-rename-dialog`, `sidebar-workspace:dialog:session-archive-and-confirm-dialog`.

## 4. Integrated PTY Terminal & Automation Schedules
- **Requested API**: `shell.openTerminal(opts?: { cwd?: string }): Promise<{ id: string; wsUrl: string }>`, `shell.listSchedules(): Promise<ScheduleTask[]>`, `shell.saveSchedule(task: ScheduleTask): Promise<void>`.
- **Why**: Powers the right-sidebar interactive terminal tab and the Automation tasks full-page manager with real backend persistence.
- **Blocked rows**: `right-sidebar-and-panels:tab:interactive-terminal-tab`, `settings-plugins-schedules:panel:schedule-task-manager-page-and-tab`.

## 5. Static Plugin Asset Serving & CSP-Safe Skin Stylesheets
- **Requested API**: Adopt `skin.css` via `document.adoptedStyleSheets` (or attach the page CSP `nonce`) in `internal/runtime/web_entry.go`, and serve `<pluginDir>/assets/*` for optional SIL OFL webfonts.
- **Why**: Currently `@piggy/skin-dsh` adopts its stylesheet via `document.adoptedStyleSheets` in `web.ts` and uses the system font stack.
- **Blocked rows**: `shell-boot:theme:theme-runtime-and-tokens`.
