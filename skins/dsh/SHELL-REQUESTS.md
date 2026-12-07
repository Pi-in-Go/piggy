# Shell API Requests for `@piggy/skin-dsh`

Every displayed figure or interactive control in `@piggy/skin-dsh` requires real backing data or actions from Piggy's shell API. Controls that cannot be backed by the shell are omitted rather than stubbed.

## 1. Unambiguous Cache-Hit Denominator & Decode Speed (`tok/s`)
- **Requested API**: Separate `uncachedInput` (or `totalPromptTokens`) on `TokenUsage` (since `internal/harness/runner.go` currently maps both uncached `input_tokens` and total `prompt_tokens` into `TokenUsage.input`), plus decode-only duration (`decodeMs`) for `tok/s`.
- **Note**: `ShellState.contextUsage` (`{ used, window }`) is now supported and used directly for the context ring.
- **Blocked rows**: `chat-transcript:widget:chat-stats-pills-and-dialogs`, `tool-cards-and-trajectory:widget:trajectory-timeline-waterfall`.

## 2. Permission Preset & Plan Mode on `sendPrompt`
- **Requested API**: Extend `shell.sendPrompt(prompt, opts)` with optional `permissionPreset?: "workspace-write" | "read-only" | "full-access"` and `planMode?: boolean` (reasoning level is now supported via `ShellState.thinkingLevels` / `shell.setThinkingLevel`).
- **Blocked rows**: `composer-and-interactions:widget:permission-preset-seat`, `composer-and-interactions:widget:plan-mode-seat-and-placeholder`, `settings-plugins-schedules:settings:settings-agent-presets`.

## 3. Message Feedback (Like/Dislike) & Share Export
- **Requested API**: `shell.submitFeedback(messageId, rating, comment?)` and `shell.shareConversation(sessionId)`.
- **Blocked rows**: `chat-transcript:widget:message-feedback-like-dislike-dialog`.
## 4. Trajectory & Tool Call Timing (Fulfilled for Tool Calls)
- **Note**: `ToolCallItem.startedAt` / `endedAt`, `ChatMessage.durationMs`, `TerminalInfo.shell`, `openTerminal`/`resizeTerminal`/`closeTerminal`/`listTerminals`, and `pinSession` are now supported and wired in `conversation.ts`, `terminal.ts`, and `sidebar.ts`.

## 5. Automation Schedules Persistence & Execution
- **Requested API**: `shell.listSchedules()`, `shell.saveSchedule(task)`, `shell.deleteSchedule(id)`, `shell.runScheduleNow(id)`.
- **Blocked rows**: `settings-plugins-schedules:panel:schedule-task-manager-page-and-tab`.

## 6. File & Image Attachment Uploads
- **Requested API**: `shell.uploadAttachment(file: File): Promise<{ receiptId: string }>` and `attachments` on `shell.sendPrompt`.
- **Blocked rows**: `composer-and-interactions:widget:attachments-rail-upload-and-limits`, `composer-and-interactions:interaction:file-drag-and-drop-overlay`.

## 7. Context Occupancy Breakdown & Agent Todos Projections
- **Requested API**: `ShellState.contextBreakdown?: { system: number; tools: number; messages: number; window: number }` and `ShellState.todos?: Array<{ content: string; status: "pending" | "in_progress" | "completed" }>`.
- **Blocked rows**: `composer-and-interactions:widget:context-occupancy-meter-popover`, `composer-and-interactions:widget:todo-panel-dock`.

## 8. Remote Connection QR Pairing, Plugin Market & Account Settings
- **Requested API**: `shell.createRemoteInvite()`, `shell.cancelRemoteInvite()`, `shell.openConfigFile()`, `shell.searchPluginMarket(q)`, `shell.listConnectors()`, `shell.listBackgroundJobs()`, `shell.getQuotaNotice()`.
- **Blocked rows**: `settings-plugins-schedules:settings:settings-remote-connection-qr-pairing`, `settings-plugins-schedules:settings:settings-language-selector`, `settings-plugins-schedules:settings:settings-account-and-notifications`, `settings-plugins-schedules:settings:settings-data-session-log-upload`, `settings-plugins-schedules:panel:plugin-market-discover-tab`, `settings-plugins-schedules:widget:connector-accounts-and-mcp-status`, `right-sidebar-and-panels:widget:background-jobs-panel-and-stream`, `chat-transcript:notice:live-quota-notice-host`.
