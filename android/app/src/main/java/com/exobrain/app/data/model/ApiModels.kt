package com.exobrain.app.data.model

import com.google.gson.annotations.SerializedName

// ========== 通用响应模型 ==========

data class ApiResponse<T>(
    @SerializedName("ok") val ok: Boolean,
    @SerializedName("data") val data: T? = null,
    @SerializedName("err") val err: String? = null
)

data class PageResponse<T>(
    @SerializedName("items") val items: List<T>,
    @SerializedName("total") val total: Int,
    @SerializedName("page") val page: Int,
    @SerializedName("page_size") val pageSize: Int,
    @SerializedName("total_pages") val totalPages: Int
)

// ========== 认证相关 ==========

data class RegisterRequest(
    @SerializedName("username") val username: String,
    @SerializedName("password") val password: String,
    @SerializedName("email") val email: String? = null
)

data class LoginRequest(
    @SerializedName("username") val username: String,
    @SerializedName("password") val password: String
)

data class AuthResponse(
    @SerializedName("token") val token: String,
    @SerializedName("user") val user: User
)

data class User(
    @SerializedName("id") val id: Long,
    @SerializedName("username") val username: String,
    @SerializedName("email") val email: String? = null,
    @SerializedName("created_at") val createdAt: String? = null,
    @SerializedName("updated_at") val updatedAt: String? = null
)

// ========== 笔记相关 ==========

data class Note(
    @SerializedName("id") val id: Long,
    @SerializedName("title") val title: String,
    @SerializedName("raw") val raw: String,
    @SerializedName("clean") val clean: String? = null,
    @SerializedName("source") val source: String? = null,
    @SerializedName("url") val url: String? = null,
    @SerializedName("author") val author: String? = null,
    @SerializedName("tags") val tags: List<String>? = null,
    @SerializedName("entities") val entities: Map<String, Any>? = null,
    @SerializedName("folder_id") val folderId: Long? = null,
    @SerializedName("is_archived") val isArchived: Boolean = false,
    @SerializedName("is_pinned") val isPinned: Boolean = false,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String? = null
)

data class CreateNoteRequest(
    @SerializedName("title") val title: String,
    @SerializedName("raw") val raw: String,
    @SerializedName("source") val source: String? = null,
    @SerializedName("url") val url: String? = null,
    @SerializedName("author") val author: String? = null,
    @SerializedName("folder_id") val folderId: Long? = null,
    @SerializedName("is_pinned") val isPinned: Boolean = false
)

data class UpdateNoteRequest(
    @SerializedName("title") val title: String? = null,
    @SerializedName("raw") val raw: String? = null,
    @SerializedName("source") val source: String? = null,
    @SerializedName("url") val url: String? = null,
    @SerializedName("author") val author: String? = null,
    @SerializedName("folder_id") val folderId: Long? = null,
    @SerializedName("is_archived") val isArchived: Boolean? = null,
    @SerializedName("is_pinned") val isPinned: Boolean? = null
)

// ========== 提醒相关 ==========

data class Reminder(
    @SerializedName("id") val id: Long,
    @SerializedName("note_id") val noteId: Long? = null,
    @SerializedName("when") val whenAt: String? = null,
    @SerializedName("text") val text: String,
    @SerializedName("channel") val channel: String? = null,
    @SerializedName("status") val status: String, // pending, done, cancelled
    @SerializedName("sent_at") val sentAt: String? = null,
    @SerializedName("repeat_rule") val repeatRule: String? = null,
    @SerializedName("repeat_config") val repeatConfig: Map<String, Any>? = null,
    @SerializedName("parent_id") val parentId: Long? = null,
    @SerializedName("next_occurrence") val nextOccurrence: String? = null,
    @SerializedName("repeat_count") val repeatCount: Int = 0,
    @SerializedName("repeat_until") val repeatUntil: String? = null,
    @SerializedName("advance_minutes") val advanceMinutes: Int = 0,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String? = null
)

data class CreateReminderRequest(
    @SerializedName("text") val text: String,
    @SerializedName("when") val `when`: String? = null,
    @SerializedName("when_at") val whenAt: String? = null,
    @SerializedName("note_id") val noteId: Long? = null,
    @SerializedName("channel") val channel: String? = null,
    @SerializedName("repeat_rule") val repeatRule: String? = null,
    @SerializedName("repeat_config") val repeatConfig: Map<String, Any>? = null,
    @SerializedName("advance_minutes") val advanceMinutes: Int = 0
)

data class UpdateReminderRequest(
    @SerializedName("text") val text: String? = null,
    @SerializedName("when") val `when`: String? = null,
    @SerializedName("when_at") val whenAt: String? = null,
    @SerializedName("status") val status: String? = null,
    @SerializedName("repeat_rule") val repeatRule: String? = null,
    @SerializedName("repeat_config") val repeatConfig: Map<String, Any>? = null,
    @SerializedName("advance_minutes") val advanceMinutes: Int? = null
)

data class PullRemindersRequest(
    @SerializedName("limit") val limit: Int? = null,
    @SerializedName("cooldown") val cooldown: Int? = null,
    @SerializedName("claim") val claim: Boolean? = null
)

data class ParseTimeRequest(
    @SerializedName("text") val text: String
)

data class ParseTimeResponse(
    @SerializedName("found") val found: Boolean,
    @SerializedName("when") val `when`: String? = null,
    @SerializedName("when_display") val whenDisplay: String? = null,
    @SerializedName("content") val content: String? = null,
    @SerializedName("message") val message: String? = null
)

// ========== 文件夹相关 ==========

data class Folder(
    @SerializedName("id") val id: Long,
    @SerializedName("name") val name: String,
    @SerializedName("parent_id") val parentId: Long? = null,
    @SerializedName("path") val path: String? = null,
    @SerializedName("color") val color: String? = null,
    @SerializedName("icon") val icon: String? = null,
    @SerializedName("order") val order: Int = 0,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String? = null
)

data class FolderTreeResponse(
    @SerializedName("folders") val folders: List<Folder>
)

data class FolderDetailResponse(
    @SerializedName("folder") val folder: Folder,
    @SerializedName("children") val children: List<Folder>? = null,
    @SerializedName("note_count") val noteCount: Int = 0
)

data class CreateFolderRequest(
    @SerializedName("name") val name: String,
    @SerializedName("parent_id") val parentId: Long? = null,
    @SerializedName("color") val color: String? = null,
    @SerializedName("icon") val icon: String? = null,
    @SerializedName("order") val order: Int = 0
)

data class UpdateFolderRequest(
    @SerializedName("name") val name: String? = null,
    @SerializedName("parent_id") val parentId: Long? = null,
    @SerializedName("color") val color: String? = null,
    @SerializedName("icon") val icon: String? = null,
    @SerializedName("order") val order: Int? = null
)

// ========== 导出相关 ==========

data class ExportAllResponse(
    @SerializedName("notes") val notes: List<Note>,
    @SerializedName("reminders") val reminders: List<Reminder>,
    @SerializedName("people") val people: List<Person>? = null,
    @SerializedName("promises") val promises: List<Promise>? = null,
    @SerializedName("exported_at") val exportedAt: String
)

data class ExportNotesResponse(
    @SerializedName("notes") val notes: List<Note>,
    @SerializedName("exported_at") val exportedAt: String
)

data class ExportRemindersResponse(
    @SerializedName("reminders") val reminders: List<Reminder>,
    @SerializedName("exported_at") val exportedAt: String
)

// ========== 笔记链接相关 ==========

data class NoteLink(
    @SerializedName("id") val id: Long,
    @SerializedName("from_note_id") val fromNoteId: Long,
    @SerializedName("to_note_id") val toNoteId: Long,
    @SerializedName("label") val label: String? = null,
    @SerializedName("created_at") val createdAt: String
)

data class CreateNoteLinkRequest(
    @SerializedName("to_note_id") val toNoteId: Long,
    @SerializedName("label") val label: String? = null
)

data class ParseNoteLinksResponse(
    @SerializedName("links") val links: List<NoteLink>,
    @SerializedName("parsed_count") val parsedCount: Int
)

// ========== 摘要相关 ==========

data class DigestResponse(
    @SerializedName("note") val note: String? = null,
    @SerializedName("sent") val sent: Boolean? = null
)

// ========== 工作流相关 ==========

data class Workflow(
    @SerializedName("id") val id: Long,
    @SerializedName("user_id") val userId: Long,
    @SerializedName("name") val name: String,
    @SerializedName("description") val description: String?,
    @SerializedName("definition") val definition: Map<String, Any>, // JSON对象
    @SerializedName("enabled") val enabled: Boolean,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String?
)

data class CreateWorkflowRequest(
    @SerializedName("name") val name: String,
    @SerializedName("description") val description: String? = null,
    @SerializedName("definition") val definition: Map<String, Any>,
    @SerializedName("enabled") val enabled: Boolean = true
)

data class UpdateWorkflowRequest(
    @SerializedName("name") val name: String? = null,
    @SerializedName("description") val description: String? = null,
    @SerializedName("definition") val definition: Map<String, Any>? = null,
    @SerializedName("enabled") val enabled: Boolean? = null
)

data class WorkflowExecution(
    @SerializedName("id") val id: Long,
    @SerializedName("workflow_id") val workflowId: Long,
    @SerializedName("status") val status: String, // running, success, failed
    @SerializedName("result") val result: Map<String, Any>?,
    @SerializedName("error") val error: String?,
    @SerializedName("started_at") val startedAt: String,
    @SerializedName("ended_at") val endedAt: String?
)

data class ExecuteWorkflowRequest(
    @SerializedName("params") val params: Map<String, Any>? = null
)

data class ExecuteWorkflowResponse(
    @SerializedName("execution_id") val executionId: Long,
    @SerializedName("status") val status: String,
    @SerializedName("result") val result: Map<String, Any>?
)

data class WorkflowTool(
    @SerializedName("name") val name: String,
    @SerializedName("description") val description: String,
    @SerializedName("parameters") val parameters: Map<String, Any>?
)

// ========== 语音指令相关 ==========

data class VoiceCommandRequest(
    @SerializedName("text") val text: String
)

data class VoiceCommand(
    @SerializedName("type") val type: String, // create_reminder, create_note, search, etc.
    @SerializedName("action") val action: String,
    @SerializedName("params") val params: Map<String, Any>,
    @SerializedName("confidence") val confidence: Double
)

data class VoiceCommandResponse(
    @SerializedName("command") val command: VoiceCommand,
    @SerializedName("result") val result: Map<String, Any>?,
    @SerializedName("success") val success: Boolean,
    @SerializedName("message") val message: String?
)

data class VoiceCommandHistory(
    @SerializedName("id") val id: Long,
    @SerializedName("text") val text: String,
    @SerializedName("command") val command: VoiceCommand,
    @SerializedName("result") val result: Map<String, Any>?,
    @SerializedName("created_at") val createdAt: String
)

// ========== 人物相关 ==========

data class BirthdayInfo(
    @SerializedName("year") val year: Int? = null,
    @SerializedName("month") val month: Int,
    @SerializedName("day") val day: Int,
    @SerializedName("confidence") val confidence: Float? = null
)

data class PersonStats(
    @SerializedName("notes") val notes: Int = 0,
    @SerializedName("reminders") val reminders: Int = 0,
    @SerializedName("promises_pending") val promisesPending: Int = 0,
    @SerializedName("promises_done") val promisesDone: Int = 0
)

data class Person(
    @SerializedName("id") val id: Long,
    @SerializedName("name") val name: String,
    @SerializedName("birthday") val birthday: BirthdayInfo? = null,
    @SerializedName("notes") val notes: String? = null,
    @SerializedName("stats") val stats: PersonStats? = null,
    @SerializedName("created_at") val createdAt: String? = null,
    @SerializedName("updated_at") val updatedAt: String? = null
)

data class PersonBirthdayInfo(
    @SerializedName("year") val year: Int? = null,
    @SerializedName("month") val month: Int,
    @SerializedName("day") val day: Int,
    @SerializedName("next_at") val nextAt: String? = null,
    @SerializedName("days_left") val daysLeft: Int? = null
)

data class PersonDetailResponse(
    @SerializedName("id") val id: Long,
    @SerializedName("name") val name: String,
    @SerializedName("contacts") val contacts: List<Contact> = emptyList(),
    @SerializedName("birthday") val birthday: PersonBirthdayInfo? = null,
    @SerializedName("stats") val stats: PersonStats? = null,
    @SerializedName("recent_notes") val recentNotes: List<Note>? = null,
    @SerializedName("upcoming_reminders") val upcomingReminders: List<Reminder>? = null,
    @SerializedName("open_promises") val openPromises: List<Promise>? = null
)

data class AddContactRequest(
    @SerializedName("kind") val kind: String, // phone, email, wechat, other
    @SerializedName("value") val value: String,
    @SerializedName("note") val note: String? = null
)

data class Contact(
    @SerializedName("id") val id: Long,
    @SerializedName("person_id") val personId: Long,
    @SerializedName("kind") val kind: String,
    @SerializedName("value") val value: String,
    @SerializedName("note") val note: String? = null,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String? = null
)

// ========== 承诺相关 ==========

data class Promise(
    @SerializedName("id") val id: Long,
    @SerializedName("person_id") val personId: Long,
    @SerializedName("assignee_id") val assigneeId: Long? = null,
    @SerializedName("text") val text: String,
    @SerializedName("due_at") val dueAt: String? = null,
    @SerializedName("status") val status: String, // pending, done, canceled
    @SerializedName("source_note_id") val sourceNoteId: Long? = null,
    @SerializedName("reminder_id") val reminderId: Long? = null,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String? = null
)

data class CreatePromiseRequest(
    @SerializedName("person_id") val personId: Long,
    @SerializedName("text") val text: String,
    @SerializedName("due_at") val dueAt: String? = null,
    @SerializedName("assignee_id") val assigneeId: Long? = null
)

data class UpdatePromiseRequest(
    @SerializedName("text") val text: String? = null,
    @SerializedName("due_at") val dueAt: String? = null,
    @SerializedName("status") val status: String? = null,
    @SerializedName("assignee_id") val assigneeId: Long? = null
)

data class PromisesOverviewResponse(
    @SerializedName("today") val today: List<Promise>? = null,
    @SerializedName("week") val week: List<Promise>? = null,
    @SerializedName("overdue") val overdue: List<Promise>? = null,
    @SerializedName("future") val future: List<Promise>? = null,
    @SerializedName("nodue") val nodue: List<Promise>? = null
)

// ========== AI聊天相关 ==========

data class ChatRequest(
    @SerializedName("message") val message: String,
    @SerializedName("thread_id") val threadId: Long? = null,
    @SerializedName("context") val context: Map<String, Any>? = null
)

data class ChatResponse(
    @SerializedName("message") val message: String,
    @SerializedName("thread_id") val threadId: Long? = null,
    @SerializedName("suggestions") val suggestions: List<String>? = null
)

data class ChatThread(
    @SerializedName("id") val id: Long,
    @SerializedName("title") val title: String? = null,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String? = null
)

data class CreateChatThreadRequest(
    @SerializedName("title") val title: String? = null
)

data class UpdateChatThreadRequest(
    @SerializedName("title") val title: String
)

data class ChatMessage(
    @SerializedName("id") val id: Long,
    @SerializedName("thread_id") val threadId: Long,
    @SerializedName("role") val role: String, // user, assistant
    @SerializedName("content") val content: String,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("edited_at") val editedAt: String? = null,
    @SerializedName("edit_count") val editCount: Int = 0
)

data class UpdateChatMessageRequest(
    @SerializedName("content") val content: String
)

data class ChatAskRequest(
    @SerializedName("query") val query: String,
    @SerializedName("use_llm") val useLlm: Boolean = false,
    @SerializedName("provider") val provider: String? = null,
    @SerializedName("model") val model: String? = null,
    @SerializedName("thread_id") val threadId: Long? = null
)

// ========== 搜索相关 ==========

data class SearchResponse(
    @SerializedName("notes") val notes: List<Note>? = null,
    @SerializedName("reminders") val reminders: List<Reminder>? = null,
    @SerializedName("people") val people: List<Person>? = null,
    @SerializedName("total") val total: Int = 0
)

// ========== 图片识别相关 ==========

data class ImageRecognizeResponse(
    @SerializedName("text") val text: String,
    @SerializedName("entities") val entities: Map<String, Any>? = null,
    @SerializedName("suggestions") val suggestions: List<String>? = null
)

// ========== 时间线相关 ==========

data class TimelineItem(
    @SerializedName("id") val id: Long,
    @SerializedName("type") val type: String, // note, reminder, promise, etc.
    @SerializedName("title") val title: String,
    @SerializedName("snippet") val snippet: String,
    @SerializedName("when") val `when`: String // ISO 8601 timestamp
)

// ========== 建议相关 ==========

data class Suggestion(
    @SerializedName("id") val id: Long,
    @SerializedName("type") val type: String,
    @SerializedName("title") val title: String,
    @SerializedName("description") val description: String? = null,
    @SerializedName("action") val action: Map<String, Any>? = null,
    @SerializedName("priority") val priority: Int = 0,
    @SerializedName("created_at") val createdAt: String
)

data class ActiveSuggestion(
    @SerializedName("id") val id: Long? = null,
    @SerializedName("type") val type: String,
    @SerializedName("title") val title: String,
    @SerializedName("content") val content: String,
    @SerializedName("action") val action: String? = null,
    @SerializedName("action_data") val actionData: Map<String, Any>? = null,
    @SerializedName("priority") val priority: Int = 0,
    @SerializedName("context") val context: Map<String, Any>? = null,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("expires_at") val expiresAt: String? = null
)

// ========== 建议相关（增强） ==========

data class ContextualSuggestion(
    @SerializedName("id") val id: Long? = null,
    @SerializedName("type") val type: String,  // reminder/note/context/prediction/recommend/insight
    @SerializedName("title") val title: String,
    @SerializedName("content") val content: String,
    @SerializedName("priority") val priority: Int,  // 1-10
    @SerializedName("expires_at") val expiresAt: String? = null,  // ISO 8601
    @SerializedName("action_data") val actionData: Map<String, Any>? = null,
    @SerializedName("metadata") val metadata: Map<String, Any>? = null
)

data class SuggestionContext(
    @SerializedName("time") val time: String? = null,  // ISO 8601
    @SerializedName("location") val location: String? = null,
    @SerializedName("recent_activities") val recentActivities: List<String>? = null,
    @SerializedName("active_reminders") val activeReminders: Int = 0,
    @SerializedName("pending_promises") val pendingPromises: Int = 0
)

data class SuggestionPreferences(
    @SerializedName("enabled") val enabled: Boolean = true,
    @SerializedName("min_priority") val minPriority: Int = 1,  // 1-10
    @SerializedName("types") val types: List<String>? = null,  // 允许的建议类型
    @SerializedName("exclude_expired") val excludeExpired: Boolean = true,
    @SerializedName("notification_enabled") val notificationEnabled: Boolean = true,
    @SerializedName("work_hours") val workHours: WorkHours? = null,
    @SerializedName("notification_pref") val notificationPref: String? = null  // quiet/normal/active
)

data class WorkHours(
    @SerializedName("start_hour") val startHour: Int,
    @SerializedName("end_hour") val endHour: Int
)

// ========== 知识中心相关 ==========

data class KnowledgeDailyResponse(
    @SerializedName("date") val date: String,
    @SerializedName("summary") val summary: String? = null,
    @SerializedName("items") val items: List<KnowledgeItemResponse>
)

data class KnowledgeSummaryResponse(
    @SerializedName("id") val id: Long,
    @SerializedName("period") val period: String,
    @SerializedName("start") val start: String,
    @SerializedName("end") val end: String,
    @SerializedName("title") val title: String,
    @SerializedName("summary") val summary: String,
    @SerializedName("bullets") val bullets: List<String>? = null,
    @SerializedName("created_at") val createdAt: String
)

data class KnowledgeItemResponse(
    @SerializedName("id") val id: Long,
    @SerializedName("kind") val kind: String,
    @SerializedName("ref_id") val refId: Long? = null,
    @SerializedName("title") val title: String,
    @SerializedName("text") val text: String,
    @SerializedName("keywords") val keywords: List<String>? = null,
    @SerializedName("entities") val entities: Map<String, Any>? = null,
    @SerializedName("topics") val topics: List<String>? = null,
    @SerializedName("created_at") val createdAt: String
)

// ========== 智能复习相关 ==========

data class ReviewCard(
    @SerializedName("id") val id: Long,
    @SerializedName("title") val title: String,
    @SerializedName("front") val front: String,
    @SerializedName("back") val back: String,
    @SerializedName("source_type") val sourceType: String? = null,
    @SerializedName("source_id") val sourceId: Long? = null,
    @SerializedName("ease_factor") val easeFactor: Double = 2.5,
    @SerializedName("interval") val interval: Int = 1,
    @SerializedName("repetitions") val repetitions: Int = 0,
    @SerializedName("next_review_at") val nextReviewAt: String? = null,
    @SerializedName("last_review_at") val lastReviewAt: String? = null,
    @SerializedName("status") val status: String = "active",
    @SerializedName("mastery_level") val masteryLevel: Int = 0,
    @SerializedName("created_at") val createdAt: String,
    @SerializedName("updated_at") val updatedAt: String? = null
)

data class CreateReviewCardRequest(
    @SerializedName("title") val title: String,
    @SerializedName("front") val front: String,
    @SerializedName("back") val back: String,
    @SerializedName("source_type") val sourceType: String? = null,
    @SerializedName("source_id") val sourceId: Long? = null
)

data class UpdateReviewCardRequest(
    @SerializedName("title") val title: String? = null,
    @SerializedName("front") val front: String? = null,
    @SerializedName("back") val back: String? = null,
    @SerializedName("status") val status: String? = null
)

data class ReviewSubmitRequest(
    @SerializedName("card_id") val cardId: Long,
    @SerializedName("quality") val quality: Int, // 0-5
    @SerializedName("session_id") val sessionId: Long? = null
)

data class ReviewSession(
    @SerializedName("id") val id: Long,
    @SerializedName("started_at") val startedAt: String,
    @SerializedName("ended_at") val endedAt: String? = null,
    @SerializedName("cards_reviewed") val cardsReviewed: Int = 0
)

data class ReviewSessionEndRequest(
    @SerializedName("total_cards") val totalCards: Int,
    @SerializedName("reviewed_cards") val reviewedCards: Int,
    @SerializedName("new_cards") val newCards: Int? = null,
    @SerializedName("review_cards") val reviewCards: Int? = null
)

data class ReviewStats(
    @SerializedName("total_cards") val totalCards: Int,
    @SerializedName("due_cards") val dueCards: Int,
    @SerializedName("today_reviews") val reviewedToday: Int,
    @SerializedName("avg_mastery") val avgMastery: Double? = null,
    @SerializedName("streak_days") val streakDays: Int? = null
)

// ========== 使用习惯相关 ==========

data class UserHabit(
    @SerializedName("type") val type: String, // work/study/social/rest/usage
    @SerializedName("pattern") val pattern: String,
    @SerializedName("frequency") val frequency: Int = 0,
    @SerializedName("confidence") val confidence: Double,
    @SerializedName("active_hours") val activeHours: List<Int>? = null,
    @SerializedName("active_days") val activeDays: List<Int>? = null,
    @SerializedName("metadata") val metadata: Map<String, Any>? = null,
    @SerializedName("last_seen") val lastSeen: String? = null
)

data class Pattern(
    @SerializedName("id") val id: Long,
    @SerializedName("type") val type: String, // meeting/time/workday/learning/social/periodic/topic/custom
    @SerializedName("name") val name: String,
    @SerializedName("description") val description: String? = null,
    @SerializedName("confidence") val confidence: Double,
    @SerializedName("frequency") val frequency: Int = 0,
    @SerializedName("last_seen") val lastSeen: String? = null,
    @SerializedName("metadata") val metadata: Map<String, Any>? = null,
    @SerializedName("is_active") val isActive: Boolean = true,
    @SerializedName("is_custom") val isCustom: Boolean = false,
    @SerializedName("created_at") val createdAt: String? = null,
    @SerializedName("updated_at") val updatedAt: String? = null
)

// ========== 模式预测相关 ==========

data class PatternStats(
    @SerializedName("type") val type: String,
    @SerializedName("name") val name: String,
    @SerializedName("frequency") val frequency: Int,
    @SerializedName("confidence") val confidence: Double,
    @SerializedName("last_seen") val lastSeen: String? = null,
    @SerializedName("avg_interval") val avgInterval: Double? = null,
    @SerializedName("next_predicted") val nextPredicted: String? = null
)

data class PatternPrediction(
    @SerializedName("id") val id: Long,
    @SerializedName("pattern_id") val patternId: Long,
    @SerializedName("predicted_at") val predictedAt: String,
    @SerializedName("confidence") val confidence: Double,
    @SerializedName("actual_occurred") val actualOccurred: Boolean? = null
)

data class GeneratePredictionsRequest(
    @SerializedName("days_ahead") val daysAhead: Int = 7
)

data class GeneratePredictionsResponse(
    @SerializedName("count") val count: Int,
    @SerializedName("predictions") val predictions: List<PatternPrediction>
)

data class RecordOccurredRequest(
    @SerializedName("occurred") val occurred: Boolean
)

data class PatternAccuracy(
    @SerializedName("pattern_id") val patternId: Long,
    @SerializedName("total_predictions") val totalPredictions: Int,
    @SerializedName("correct_predictions") val correctPredictions: Int,
    @SerializedName("accuracy_rate") val accuracyRate: Double
)

data class CreatePatternRequest(
    @SerializedName("type") val type: String, // meeting/time/workday/learning/social/periodic/topic/custom
    @SerializedName("name") val name: String,
    @SerializedName("description") val description: String? = null,
    @SerializedName("keywords") val keywords: List<String>? = null,
    @SerializedName("metadata") val metadata: Map<String, Any>? = null
)

data class UpdatePatternRequest(
    @SerializedName("is_active") val isActive: Boolean? = null,
    @SerializedName("description") val description: String? = null,
    @SerializedName("metadata") val metadata: Map<String, Any>? = null
)

data class PersonalizedRecommendation(
    @SerializedName("id") val id: Long,
    @SerializedName("type") val type: String,
    @SerializedName("title") val title: String,
    @SerializedName("content") val content: String? = null,
    @SerializedName("item_id") val itemId: Long? = null,
    @SerializedName("reason") val reason: String? = null,
    @SerializedName("confidence") val confidence: Double? = null,
    @SerializedName("metadata") val metadata: Map<String, Any>? = null,
    @SerializedName("created_at") val createdAt: String
)

// ========== 数据分析相关 ==========

data class EfficiencyInfo(
    @SerializedName("reminder_completion_rate") val reminderCompletionRate: Double,
    @SerializedName("promise_completion_rate") val promiseCompletionRate: Double
)

data class ActivityType(
    @SerializedName("type") val type: String,
    @SerializedName("count") val count: Int,
    @SerializedName("percentage") val percentage: Double
)

data class HourlyData(
    @SerializedName("hour") val hour: Int,
    @SerializedName("total_count") val totalCount: Int
)

data class TimeUsageAnalysis(
    @SerializedName("period") val period: String,
    @SerializedName("total_minutes") val totalMinutes: Int,
    @SerializedName("by_category") val byCategory: Map<String, Int>? = null,
    @SerializedName("by_day") val byDay: List<DayUsage>? = null,
    @SerializedName("efficiency") val efficiency: EfficiencyInfo? = null,
    @SerializedName("activity_types") val activityTypes: List<ActivityType>? = null,
    @SerializedName("hourly_dist") val hourlyDist: List<HourlyData>? = null
)

data class DayUsage(
    @SerializedName("date") val date: String,
    @SerializedName("minutes") val minutes: Int
)

data class TrendAnalysis(
    @SerializedName("type") val type: String,
    @SerializedName("period") val period: String,
    @SerializedName("trend") val trend: String, // up, down, stable
    @SerializedName("data_points") val dataPoints: List<DataPoint>? = null,
    @SerializedName("growth_rate") val growthRate: Double = 0.0
)

data class DataPoint(
    @SerializedName("date") val date: String,
    @SerializedName("value") val value: Double
)

data class Anomaly(
    @SerializedName("id") val id: Long,
    @SerializedName("type") val type: String,
    @SerializedName("description") val description: String,
    @SerializedName("detected_at") val detectedAt: String,
    @SerializedName("severity") val severity: String // low, medium, high
)

// ========== 知识图谱相关 ==========

data class GraphResponse(
    @SerializedName("nodes") val nodes: List<GraphNode>,
    @SerializedName("edges") val edges: List<GraphEdge>
)

data class GraphNode(
    @SerializedName("id") val id: String,
    @SerializedName("type") val type: String, // note, person, reminder, etc.
    @SerializedName("label") val label: String,
    @SerializedName("raw_id") val rawId: Long? = null,
    @SerializedName("properties") val properties: Map<String, Any>? = null
)

data class GraphEdge(
    @SerializedName("from") val from: String,
    @SerializedName("to") val to: String,
    @SerializedName("label") val label: String,
    @SerializedName("w") val weight: Double = 1.0
)

data class CreateEdgeRequest(
    @SerializedName("from_type") val fromType: String,
    @SerializedName("from_id") val fromId: Long,
    @SerializedName("to_type") val toType: String,
    @SerializedName("to_id") val toId: Long,
    @SerializedName("label") val label: String,
    @SerializedName("weight") val weight: Double = 1.0
)

// ========== 地图服务相关 ==========

data class GeocodeResult(
    @SerializedName("address") val address: String,
    @SerializedName("lat") val lat: Double,
    @SerializedName("lon") val lon: Double,
    @SerializedName("components") val components: Map<String, String>? = null
)

data class ForwardGeocodeResult(
    @SerializedName("lat") val lat: Double,
    @SerializedName("lon") val lon: Double,
    @SerializedName("address") val address: String? = null,
    @SerializedName("confidence") val confidence: Double? = null
)

data class Place(
    @SerializedName("id") val id: String? = null,
    @SerializedName("name") val name: String,
    @SerializedName("address") val address: String? = null,
    @SerializedName("lat") val lat: Double,
    @SerializedName("lon") val lon: Double,
    @SerializedName("distance") val distance: Double? = null,
    @SerializedName("type") val type: String? = null,
    @SerializedName("rating") val rating: Double? = null
)

data class RouteResult(
    @SerializedName("distance") val distance: Double, // 米
    @SerializedName("duration") val duration: Int, // 秒
    @SerializedName("steps") val steps: List<RouteStep>? = null,
    @SerializedName("polyline") val polyline: String? = null
)

data class RouteStep(
    @SerializedName("instruction") val instruction: String,
    @SerializedName("distance") val distance: Double,
    @SerializedName("duration") val duration: Int,
    @SerializedName("start_location") val startLocation: Location,
    @SerializedName("end_location") val endLocation: Location
)

data class Location(
    @SerializedName("lat") val lat: Double,
    @SerializedName("lon") val lon: Double
)

// ========== 聊天截图导入相关 ==========

data class ChatshotImportResponse(
    @SerializedName("person_id") val personId: Long,
    @SerializedName("notes") val notes: List<ChatshotNote>? = null
)

data class ChatshotNote(
    @SerializedName("id") val id: Long,
    @SerializedName("title") val title: String,
    @SerializedName("when") val `when`: String? = null,
    @SerializedName("url") val url: String? = null
)

// ========== 标签相关 ==========

data class SetTagColorRequest(
    @SerializedName("color") val color: String
)