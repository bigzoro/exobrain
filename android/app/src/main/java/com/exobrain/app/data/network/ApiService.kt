package com.exobrain.app.data.network

import com.exobrain.app.data.model.*
import okhttp3.MultipartBody
import retrofit2.Response
import retrofit2.http.*

/**
 * API接口定义
 * 对应后端的 /api 路由
 */
interface ApiService {
    
    // ========== 认证相关 ==========
    @POST("/api/auth/register")
    suspend fun register(@Body request: RegisterRequest): Response<ApiResponse<AuthResponse>>
    
    @POST("/api/auth/login")
    suspend fun login(@Body request: LoginRequest): Response<ApiResponse<AuthResponse>>
    
    @GET("/api/auth/me")
    suspend fun getMe(): Response<ApiResponse<User>>
    
    @PUT("/api/auth/me")
    suspend fun updateProfile(@Body request: UpdateUserProfileRequest): Response<ApiResponse<User>>
    
    @POST("/api/auth/refresh")
    suspend fun refreshToken(): Response<ApiResponse<AuthResponse>>
    
    @POST("/api/auth/logout")
    suspend fun logout(): Response<ApiResponse<Unit>>
    
    // ========== 健康检查 ==========
    @GET("/api/health")
    suspend fun health(): Response<ApiResponse<Unit>>
    
    // ========== 笔记相关 ==========
    @GET("/api/notes")
    suspend fun listNotes(@Query("q") query: String? = null): Response<ApiResponse<List<Note>>>
    
    @GET("/api/notes/page")
    suspend fun listNotesPage(@QueryMap params: Map<String, String>): Response<ApiResponse<PageResponse<Note>>>
    
    @GET("/api/notes/{id}")
    suspend fun getNote(@Path("id") id: Long): Response<ApiResponse<Note>>
    
    @POST("/api/notes")
    suspend fun createNote(@Body note: CreateNoteRequest): Response<ApiResponse<Note>>
    
    @PATCH("/api/notes/{id}")
    suspend fun updateNote(@Path("id") id: Long, @Body note: UpdateNoteRequest): Response<ApiResponse<Note>>
    
    @DELETE("/api/notes/{id}")
    suspend fun deleteNote(@Path("id") id: Long): Response<ApiResponse<Unit>>
    
    // ========== 提醒相关 ==========
    @GET("/api/reminders")
    suspend fun listReminders(): Response<ApiResponse<List<Reminder>>>
    
    @GET("/api/reminders/page")
    suspend fun listRemindersPage(@QueryMap params: Map<String, String>): Response<ApiResponse<PageResponse<Reminder>>>
    
    @POST("/api/reminders")
    suspend fun createReminder(@Body reminder: CreateReminderRequest): Response<ApiResponse<Reminder>>
    
    @PATCH("/api/reminders/{id}")
    suspend fun updateReminder(@Path("id") id: Long, @Body reminder: UpdateReminderRequest): Response<ApiResponse<Reminder>>
    
    @DELETE("/api/reminders/{id}")
    suspend fun deleteReminder(@Path("id") id: Long): Response<ApiResponse<Unit>>
    
    @POST("/api/reminders/pull")
    suspend fun pullDueReminders(@Body request: PullRemindersRequest): Response<ApiResponse<List<Reminder>>>
    
    @POST("/api/reminders/parse-time")
    suspend fun parseNaturalTime(@Body request: ParseTimeRequest): Response<ApiResponse<ParseTimeResponse>>
    
    // ========== 文件夹相关 ==========
    @GET("/api/folders")
    suspend fun listFolders(): Response<ApiResponse<FolderTreeResponse>>
    
    @GET("/api/folders/{id}")
    suspend fun getFolder(@Path("id") id: Long): Response<ApiResponse<FolderDetailResponse>>
    
    @POST("/api/folders")
    suspend fun createFolder(@Body request: CreateFolderRequest): Response<ApiResponse<Folder>>
    
    @PATCH("/api/folders/{id}")
    suspend fun updateFolder(@Path("id") id: Long, @Body request: UpdateFolderRequest): Response<ApiResponse<Folder>>
    
    @DELETE("/api/folders/{id}")
    suspend fun deleteFolder(@Path("id") id: Long): Response<ApiResponse<Unit>>
    
    @GET("/api/folders/{id}/notes")
    suspend fun listFolderNotes(@Path("id") id: Long): Response<ApiResponse<List<Note>>>
    
    // ========== 导出相关 ==========
    @GET("/api/export/all")
    suspend fun exportAll(): Response<ApiResponse<ExportAllResponse>>
    
    @GET("/api/export/notes")
    suspend fun exportNotes(): Response<ApiResponse<ExportNotesResponse>>
    
    @GET("/api/export/reminders")
    suspend fun exportReminders(): Response<ApiResponse<ExportRemindersResponse>>
    
    // ========== 笔记链接相关 ==========
    @POST("/api/notes/{id}/links")
    suspend fun createNoteLink(@Path("id") id: Long, @Body request: CreateNoteLinkRequest): Response<ApiResponse<NoteLink>>
    
    @GET("/api/notes/{id}/links")
    suspend fun getNoteLinks(@Path("id") id: Long): Response<ApiResponse<List<NoteLink>>>
    
    @GET("/api/notes/{id}/backlinks")
    suspend fun getNoteBacklinks(@Path("id") id: Long): Response<ApiResponse<List<NoteLink>>>
    
    @DELETE("/api/notes/{id}/links/{link_id}")
    suspend fun deleteNoteLink(@Path("id") id: Long, @Path("link_id") linkId: Long): Response<ApiResponse<Unit>>
    
    @POST("/api/notes/{id}/parse-links")
    suspend fun parseNoteLinks(@Path("id") id: Long): Response<ApiResponse<ParseNoteLinksResponse>>
    
    // ========== 日历相关 ==========
    @GET("/api/calendar.ics")
    suspend fun getCalendarICS(@Query("token") token: String): okhttp3.ResponseBody
    
    // ========== 摘要相关 ==========
    @POST("/api/digest/send")
    suspend fun sendDigest(@Query("range") range: String = "weekly"): Response<ApiResponse<DigestResponse>>
    
    // ========== 工作流相关 ==========
    @GET("/api/workflows")
    suspend fun listWorkflows(): Response<ApiResponse<List<Workflow>>>
    
    @GET("/api/workflows/{id}")
    suspend fun getWorkflow(@Path("id") id: Long): Response<ApiResponse<Workflow>>
    
    @POST("/api/workflows")
    suspend fun createWorkflow(@Body request: CreateWorkflowRequest): Response<ApiResponse<Workflow>>
    
    @PATCH("/api/workflows/{id}")
    suspend fun updateWorkflow(@Path("id") id: Long, @Body request: UpdateWorkflowRequest): Response<ApiResponse<Workflow>>
    
    @DELETE("/api/workflows/{id}")
    suspend fun deleteWorkflow(@Path("id") id: Long): Response<ApiResponse<Unit>>
    
    @POST("/api/workflows/{id}/execute")
    suspend fun executeWorkflow(@Path("id") id: Long, @Body request: ExecuteWorkflowRequest): Response<ApiResponse<WorkflowExecution>>
    
    @GET("/api/workflows/{id}/executions")
    suspend fun listWorkflowExecutions(@Path("id") id: Long, @Query("limit") limit: Int = 20): Response<ApiResponse<List<WorkflowExecution>>>
    
    @GET("/api/tools")
    suspend fun listTools(): Response<ApiResponse<List<WorkflowTool>>>
    
    @POST("/api/tools/{name}/execute")
    suspend fun executeTool(@Path("name") name: String, @Body request: Map<String, Any>): Response<ApiResponse<Map<String, Any>>>
    
    // ========== 语音指令相关 ==========
    @POST("/api/voice/command")
    suspend fun executeVoiceCommand(@Body request: VoiceCommandRequest): Response<ApiResponse<VoiceCommandResponse>>
    
    @GET("/api/voice/commands")
    suspend fun listVoiceCommands(@Query("limit") limit: Int = 20): Response<ApiResponse<List<VoiceCommandHistory>>>
    
    // ========== 人物相关 ==========
    @GET("/api/people/search")
    suspend fun searchPeople(@Query("q") query: String? = null, @Query("limit") limit: Int? = null): Response<ApiResponse<List<Person>>>
    
    @GET("/api/people/{id}")
    suspend fun getPerson(@Path("id") id: Long): Response<ApiResponse<PersonDetailResponse>>
    
    @POST("/api/people/{id}/contacts")
    suspend fun addContact(@Path("id") id: Long, @Body contact: AddContactRequest): Response<ApiResponse<Contact>>
    
    @GET("/api/people/batch")
    suspend fun getPeopleBatch(@Query("ids") ids: String): Response<ApiResponse<Map<Long, String>>>
    
    // ========== 承诺相关 ==========
    @GET("/api/promises")
    suspend fun listPromises(@QueryMap params: Map<String, String>): Response<ApiResponse<List<Promise>>>
    
    @POST("/api/promises")
    suspend fun createPromise(@Body promise: CreatePromiseRequest): Response<ApiResponse<Promise>>
    
    @PATCH("/api/promises/{id}")
    suspend fun updatePromise(@Path("id") id: Long, @Body promise: UpdatePromiseRequest): Response<ApiResponse<Promise>>
    
    @GET("/api/promises/overview")
    suspend fun getPromisesOverview(): Response<ApiResponse<PromisesOverviewResponse>>
    
    // ========== AI聊天相关 ==========
    @POST("/api/chat/agent")
    suspend fun chatAgent(@Body request: ChatRequest): Response<ApiResponse<ChatResponse>>
    
    @GET("/api/chat/threads")
    suspend fun listChatThreads(): Response<ApiResponse<List<ChatThread>>>
    
    @POST("/api/chat/threads")
    suspend fun createChatThread(@Body request: CreateChatThreadRequest): Response<ApiResponse<ChatThread>>
    
    @PATCH("/api/chat/threads/{id}")
    suspend fun updateChatThread(@Path("id") id: Long, @Body request: UpdateChatThreadRequest): Response<ApiResponse<ChatThread>>
    
    @DELETE("/api/chat/threads/{id}")
    suspend fun deleteChatThread(@Path("id") id: Long): Response<ApiResponse<Unit>>
    
    @GET("/api/chat/threads/{id}/messages")
    suspend fun getChatMessages(@Path("id") threadId: Long): Response<ApiResponse<List<ChatMessage>>>
    
    @PATCH("/api/chat/messages/{id}")
    suspend fun updateChatMessage(@Path("id") id: Long, @Body request: UpdateChatMessageRequest): Response<ApiResponse<ChatMessage>>
    
    @DELETE("/api/chat/messages/{id}")
    suspend fun deleteChatMessage(@Path("id") id: Long): Response<ApiResponse<Unit>>
    
    @POST("/api/chat/ask")
    suspend fun chatAsk(@Body request: ChatAskRequest): Response<ApiResponse<ChatResponse>>
    
    // ========== 搜索相关 ==========
    @GET("/api/search")
    suspend fun search(@QueryMap params: Map<String, String>): Response<ApiResponse<SearchResponse>>
    
    @GET("/api/search/semantic")
    suspend fun searchSemantic(@Query("q") query: String): Response<ApiResponse<SearchResponse>>
    
    @GET("/api/search/advanced")
    suspend fun searchAdvanced(@QueryMap params: Map<String, String>): Response<ApiResponse<SearchResponse>>
    
    // ========== 图片识别 ==========
    @Multipart
    @POST("/api/images/recognize")
    suspend fun imageRecognize(@Part file: okhttp3.MultipartBody.Part): Response<ApiResponse<ImageRecognizeResponse>>
    
    // ========== 设置相关 ==========
    @GET("/api/settings")
    suspend fun getSettings(): Response<ApiResponse<Map<String, String>>>
    
    @PUT("/api/settings")
    suspend fun updateSettings(@Body settings: Map<String, String>): Response<ApiResponse<Map<String, String>>>
    
    @POST("/api/settings/rotate-ics-token")
    suspend fun rotateIcsToken(): Response<ApiResponse<Map<String, String>>>
    
    // ========== 时间线 ==========
    @GET("/api/timeline")
    suspend fun getTimeline(@QueryMap params: Map<String, String>): Response<ApiResponse<List<TimelineItem>>>
    
    // ========== 建议 ==========
    @GET("/api/suggestions")
    suspend fun getSuggestions(@Query("limit") limit: Int = 10): Response<ApiResponse<List<Suggestion>>>
    
    // ========== 知识中心 ==========
    @GET("/api/knowledge/daily")
    suspend fun getKnowledgeDaily(@Query("date") date: String? = null): Response<ApiResponse<KnowledgeDailyResponse>>
    
    @GET("/api/knowledge/summaries")
    suspend fun getKnowledgeSummaries(): Response<ApiResponse<List<KnowledgeSummaryResponse>>>
    
    @GET("/api/knowledge/search")
    suspend fun searchKnowledge(@Query("q") query: String): Response<ApiResponse<List<KnowledgeItemResponse>>>
    
    // ========== 智能复习 ==========
    @GET("/api/review/cards")
    suspend fun listReviewCards(@QueryMap params: Map<String, String>): Response<ApiResponse<List<ReviewCard>>>
    
    @GET("/api/review/cards/{id}")
    suspend fun getReviewCard(@Path("id") id: Long): Response<ApiResponse<ReviewCard>>
    
    @POST("/api/review/cards")
    suspend fun createReviewCard(@Body request: CreateReviewCardRequest): Response<ApiResponse<ReviewCard>>
    
    @PATCH("/api/review/cards/{id}")
    suspend fun updateReviewCard(@Path("id") id: Long, @Body request: UpdateReviewCardRequest): Response<ApiResponse<ReviewCard>>
    
    @DELETE("/api/review/cards/{id}")
    suspend fun deleteReviewCard(@Path("id") id: Long): Response<ApiResponse<Unit>>
    
    @GET("/api/review/due")
    suspend fun getReviewDue(@Query("limit") limit: Int = 20): Response<ApiResponse<List<ReviewCard>>>
    
    @POST("/api/review/submit")
    suspend fun submitReview(@Body request: ReviewSubmitRequest): Response<ApiResponse<Unit>>
    
    @POST("/api/review/session/start")
    suspend fun startReviewSession(): Response<ApiResponse<ReviewSession>>
    
    @POST("/api/review/session/{id}/end")
    suspend fun endReviewSession(@Path("id") sessionId: Long, @Body request: ReviewSessionEndRequest): Response<ApiResponse<Unit>>
    
    @GET("/api/review/stats")
    suspend fun getReviewStats(): Response<ApiResponse<ReviewStats>>
    
    @POST("/api/review/cards/from-note/{noteId}")
    suspend fun generateCardFromNote(@Path("noteId") noteId: Long): Response<ApiResponse<ReviewCard>>
    
    // ========== 使用习惯 ==========
    @GET("/api/habits")
    suspend fun getUserHabits(@Query("days") days: Int = 30): Response<ApiResponse<List<UserHabit>>>
    
    @GET("/api/habits/recommendations")
    suspend fun getPersonalizedRecommendations(@Query("days") days: Int = 30): Response<ApiResponse<List<PersonalizedRecommendation>>>
    
    // ========== 数据分析 ==========
    @GET("/api/analytics/time-usage")
    suspend fun getTimeUsageAnalysis(
        @Query("period") period: String? = null,
        @Query("days") days: Int? = null
    ): Response<ApiResponse<TimeUsageAnalysis>>
    
    @GET("/api/analytics/trends")
    suspend fun getTrendAnalysis(
        @Query("type") type: String? = null,
        @Query("period") period: String? = null,
        @Query("days") days: Int? = null
    ): Response<ApiResponse<TrendAnalysis>>
    
    @GET("/api/analytics/anomalies")
    suspend fun getAnomalies(): Response<ApiResponse<List<Anomaly>>>
    
    // ========== 知识图谱 ==========
    @GET("/api/graph/ego")
    suspend fun getGraphEgo(
        @Query("type") type: String,
        @Query("id") id: Long,
        @Query("depth") depth: Int = 2,
        @Query("limit") limit: Int = 800
    ): Response<ApiResponse<GraphResponse>>
    
    @GET("/api/graph/person")
    suspend fun findPersonByName(@Query("name") name: String): Response<ApiResponse<Person>>
    
    @POST("/api/graph/edge")
    suspend fun createEdge(@Body request: CreateEdgeRequest): Response<ApiResponse<Unit>>
    
    // ========== 智能建议 ==========
    @GET("/api/suggestions/active")
    suspend fun getActiveSuggestions(
        @Query("time") time: String? = null,
        @Query("location") location: String? = null
    ): Response<ApiResponse<List<ActiveSuggestion>>>
    
    @POST("/api/suggestions/active/generate")
    suspend fun generateActiveSuggestions(
        @Body context: Map<String, Any>
    ): Response<ApiResponse<List<ActiveSuggestion>>>
    
    // ========== 建议相关（增强） ==========
    @GET("/api/suggestions/contextual")
    suspend fun getContextualSuggestions(
        @Query("limit") limit: Int = 10,
        @Query("include_anomalies") includeAnomalies: Boolean = true,
        @Query("include_predictions") includePredictions: Boolean = true
    ): Response<ApiResponse<List<ContextualSuggestion>>>
    
    @GET("/api/suggestions/context")
    suspend fun getSuggestionContext(): Response<ApiResponse<SuggestionContext>>
    
    @GET("/api/suggestions/preferences")
    suspend fun getSuggestionPreferences(): Response<ApiResponse<SuggestionPreferences>>
    
    @PUT("/api/suggestions/preferences")
    suspend fun updateSuggestionPreferences(
        @Body preferences: SuggestionPreferences
    ): Response<ApiResponse<SuggestionPreferences>>
    
    // ========== 聊天截图导入 ==========
    @Multipart
    @POST("/api/chatshots/import")
    suspend fun importChatshots(
        @Part("person") person: String,
        @Part("platform") platform: String?,
        @Part("author") author: String?,
        @Part files: List<MultipartBody.Part>
    ): Response<ApiResponse<ChatshotImportResponse>>
    
    // ========== 推送通知 ==========
    @POST("/api/push/device/register")
    suspend fun registerPushDevice(@Body request: RegisterPushDeviceRequest): Response<ApiResponse<PushDevice>>
    
    @POST("/api/push/device/unregister")
    suspend fun unregisterPushDevice(@Body request: UnregisterPushDeviceRequest): Response<ApiResponse<Unit>>
    
    @GET("/api/push/device/list")
    suspend fun listPushDevices(): Response<ApiResponse<List<PushDevice>>>
    
    @GET("/api/push/notifications")
    suspend fun listPushNotifications(@Query("limit") limit: Int = 20): Response<ApiResponse<List<PushNotification>>>
    
    // ========== 地图服务 ==========
    @GET("/api/location/geocode")
    suspend fun geocode(@Query("lat") lat: Double, @Query("lon") lon: Double): Response<ApiResponse<GeocodeResult>>
    
    @GET("/api/location/forward-geocode")
    suspend fun forwardGeocode(@Query("address") address: String): Response<ApiResponse<ForwardGeocodeResult>>
    
    @GET("/api/location/search-place")
    suspend fun searchPlace(
        @Query("keyword") keyword: String,
        @Query("lat") lat: Double? = null,
        @Query("lon") lon: Double? = null,
        @Query("radius") radius: Int? = null
    ): Response<ApiResponse<List<Place>>>
    
    @GET("/api/location/route")
    suspend fun routePlanning(
        @Query("origin_lat") originLat: Double,
        @Query("origin_lon") originLon: Double,
        @Query("dest_lat") destLat: Double,
        @Query("dest_lon") destLon: Double,
        @Query("mode") mode: String = "driving"
    ): Response<ApiResponse<RouteResult>>
    
    @GET("/api/location/nearby")
    suspend fun nearbySearch(
        @Query("lat") lat: Double,
        @Query("lon") lon: Double,
        @Query("keyword") keyword: String? = null,
        @Query("radius") radius: Int? = null
    ): Response<ApiResponse<List<Place>>>
    
    // ========== 标签相关 ==========
    @GET("/api/tags")
    suspend fun listTags(): Response<ApiResponse<List<String>>>
    
    @GET("/api/tags/stats")
    suspend fun getTagStats(): Response<ApiResponse<Map<String, Any>>>
    
    @POST("/api/tags/{tag}/color")
    suspend fun setTagColor(
        @Path("tag") tag: String,
        @Body request: SetTagColorRequest
    ): Response<ApiResponse<Unit>>
    
    // ========== 模式预测相关 ==========
    @GET("/api/patterns")
    suspend fun listPatterns(): Response<ApiResponse<List<Pattern>>>
    
    @GET("/api/patterns/predictions")
    suspend fun getPatternPredictions(
        @Query("days") days: Int = 7
    ): Response<ApiResponse<List<PatternStats>>>
    
    @POST("/api/patterns/generate-predictions")
    suspend fun generatePatternPredictions(
        @Body request: GeneratePredictionsRequest
    ): Response<ApiResponse<GeneratePredictionsResponse>>
    
    @POST("/api/patterns/{id}/occurred")
    suspend fun recordPatternOccurred(
        @Path("id") id: Long,
        @Body request: RecordOccurredRequest
    ): Response<ApiResponse<Unit>>
    
    @GET("/api/patterns/{id}/accuracy")
    suspend fun getPatternAccuracy(
        @Path("id") id: Long
    ): Response<ApiResponse<PatternAccuracy>>
    
    @POST("/api/patterns")
    suspend fun createPattern(@Body request: CreatePatternRequest): Response<ApiResponse<Pattern>>
    
    @PATCH("/api/patterns/{id}")
    suspend fun updatePattern(
        @Path("id") id: Long,
        @Body request: UpdatePatternRequest
    ): Response<ApiResponse<Pattern>>
    
    @DELETE("/api/patterns/{id}")
    suspend fun deletePattern(@Path("id") id: Long): Response<ApiResponse<Unit>>
}

