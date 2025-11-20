// frontend/src/api/api.js
const API_BASE = import.meta.env?.VITE_API_BASE || '/api';

// 请求去重：防止相同请求并发
const pendingRequests = new Map();
// 请求节流：防止频繁请求
const requestThrottle = new Map();
const THROTTLE_DELAY = 1000; // 1秒内相同请求只执行一次

async function request(path, opts = {}) {
    const isForm = opts.body instanceof FormData;
    const headers = {
        ...(isForm ? {} : { 'Content-Type': 'application/json' }),
        ...(opts.headers || {}),
    };
    
    // 添加认证 Token
    const token = localStorage.getItem('auth_token');
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }
    
    // 生成请求唯一标识（GET 请求去重）
    const requestKey = opts.method === 'GET' || !opts.method 
        ? `${opts.method || 'GET'}:${path}` 
        : null;
    
    // 请求去重：如果相同请求正在处理，返回同一个 Promise
    if (requestKey && pendingRequests.has(requestKey)) {
        return pendingRequests.get(requestKey);
    }
    
    // 请求节流：检查是否在节流期内
    if (requestKey && requestThrottle.has(requestKey)) {
        const lastRequestTime = requestThrottle.get(requestKey);
        const now = Date.now();
        const timeSinceLastRequest = now - lastRequestTime;
        if (timeSinceLastRequest < THROTTLE_DELAY) {
            // 在节流期内，返回缓存的 Promise 或直接返回
            if (pendingRequests.has(requestKey)) {
                return pendingRequests.get(requestKey);
            }
            // 等待节流期结束后再请求
            const waitTime = THROTTLE_DELAY - timeSinceLastRequest;
            await new Promise(resolve => setTimeout(resolve, waitTime));
            // 等待后再次检查是否有缓存的请求
            if (pendingRequests.has(requestKey)) {
                return pendingRequests.get(requestKey);
            }
        }
    }
    
    // 记录请求时间
    if (requestKey) {
        requestThrottle.set(requestKey, Date.now());
    }
    
    // 创建请求 Promise
    const requestPromise = (async () => {
        try {
            const res = await fetch(API_BASE + path, {
                method: opts.method || 'GET',
                headers,
                body: opts.body,
                credentials: 'omit',
            });
            
            // 处理 429 请求过于频繁
            if (res.status === 429) {
                // 清除节流记录，等待更长时间
                if (requestKey) {
                    requestThrottle.set(requestKey, Date.now() + 10000); // 10秒内不再请求
                    // 同时清除 pending 请求，避免重复请求
                    pendingRequests.delete(requestKey);
                }
                throw new Error('请求过于频繁，请稍后再试');
            }
            
            // 处理 401 未授权
            if (res.status === 401) {
                // 清除本地 Token
                localStorage.removeItem('auth_token');
                localStorage.removeItem('auth_user');
                // 使用 router 跳转而不是 window.location，避免页面刷新
                // 注意：这里不能使用 Vue Router，因为 api.js 是纯 JS 模块
                // 但可以检查是否已经在登录页，避免循环跳转
                if (window.location.pathname !== '/login') {
                    // 延迟跳转，避免在请求处理中直接跳转
                    // 使用 replace 而不是 href，避免在历史记录中留下记录
                    setTimeout(() => {
                        if (window.location.pathname !== '/login') {
                            window.location.replace('/login');
                        }
                    }, 100);
                }
                throw new Error('未授权，请重新登录');
            }
            
            const data = await res.json().catch(() => ({}));
            if (!res.ok || data.ok === false) throw new Error(data.err || res.statusText);
            return data.data !== undefined ? data.data : data;
        } finally {
            // 请求完成后清除 pending 记录
            if (requestKey) {
                pendingRequests.delete(requestKey);
            }
        }
    })();
    
    // 缓存 GET 请求的 Promise
    if (requestKey) {
        pendingRequests.set(requestKey, requestPromise);
    }
    
    return requestPromise;
}

export const api = {
    health: () => request('/health'),

    // People
    peopleSearch: (qs='') => request('/people/search' + (qs||'')),
    getPerson: (id) => request('/people/' + id),
    addContact: (personId, payload) => request(`/people/${personId}/contacts`, { method: 'POST', body: JSON.stringify(payload) }),

    // Promises
    listPromises: (qs='') => request('/promises' + (qs||'')),
    createPromise: (payload) => request('/promises', { method:'POST', body: JSON.stringify(payload)}),
    updatePromise: (id, payload) => request(`/promises/${id}`, { method:'PATCH', body: JSON.stringify(payload)}),

    // Notes
    createNote: (payload) => request('/notes', { method: 'POST', body: JSON.stringify(payload) }),
    listNotes: (q = '') => request('/notes' + (q ? `?q=${encodeURIComponent(q)}` : '')),
    getNote: (id) => request(`/notes/${id}`),
    updateNote: (id, payload) => request(`/notes/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
    deleteNote: (id) => request(`/notes/${id}`, { method: 'DELETE' }),
    listNotesPage: (params) => request('/notes/page' + (params || '')),
    listRemindersPage: (params) => request('/reminders/page' + (params || '')),

    // Reminders
    createReminder: (payload) => request('/reminders', { method: 'POST', body: JSON.stringify(payload) }),
    listReminders: () => request('/reminders'),
    updateReminder: (id, payload) => request(`/reminders/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
    deleteReminder: (id) => request(`/reminders/${id}`, { method: 'DELETE' }),
    pullDueReminders: (payload) => request('/reminders/pull', { method: 'POST', body: JSON.stringify(payload) }),
    parseNaturalTime: (text) => request('/reminders/parse-time', { method: 'POST', body: JSON.stringify({ text }) }),
    
    // Tags
    listTags: () => request('/tags'),
    getTagStats: () => request('/tags/stats'),
    setTagColor: (tag, color) => request(`/tags/${encodeURIComponent(tag)}/color`, { method: 'POST', body: JSON.stringify({ color }) }),
    
    // Export
    exportAll: () => request('/export/all'),
    exportNotes: () => request('/export/notes'),
    exportReminders: () => request('/export/reminders'),

    // Search
    search: (params = '') => request('/search' + (params || '')),
    searchAdvanced: (params = '') => request('/search/advanced' + (params || '')),
    // Search (semantic optional)
    searchSemantic: (q) => request('/search/semantic?q=' + encodeURIComponent(q)),

    // 统一的图片识别（合并OCR和聊天截图）
    imageRecognize: (formData) => request('/images/recognize', { method: 'POST', body: formData }),
    
    // AI能力增强
    getActiveSuggestions: (context) => request('/suggestions/active' + (context ? '?' + new URLSearchParams(context).toString() : '')),
    generateActiveSuggestions: (context) => request('/suggestions/active/generate', { method: 'POST', body: JSON.stringify({ context }) }),
    getUserHabits: (days) => request('/habits' + (days ? '?days=' + days : '')),
    getPersonalizedRecommendations: (days) => request('/habits/recommendations' + (days ? '?days=' + days : '')),
    
    // AI增强功能
    analyzeMultimodal: (content, contentType) => request('/ai/multimodal/analyze', { method: 'POST', body: JSON.stringify({ content, content_type: contentType }) }),
    getProactiveSuggestions: (context) => request('/ai/suggestions/proactive' + (context ? '?' + new URLSearchParams(context).toString() : '')),
    generateEnhancedSummary: (content, summaryType) => request('/ai/summary/enhanced', { method: 'POST', body: JSON.stringify({ content, summary_type: summaryType || 'note' }) }),
    understandContext: (query, conversationHistory) => request('/ai/context/understand', { method: 'POST', body: JSON.stringify({ query, conversation_history: conversationHistory || [] }) }),
    getPersonalizedRecommendationsAI: (days) => request('/ai/recommendations/personalized' + (days ? '?days=' + days : '')),
    
    // 数据分析和洞察
    getTimeUsageAnalysis: (period, days) => {
        const params = new URLSearchParams()
        if (period) params.append('period', period)
        if (days) params.append('days', days)
        return request('/analytics/time-usage' + (params.toString() ? '?' + params.toString() : ''))
    },
    getTrendAnalysis: (type, period, days) => {
        const params = new URLSearchParams()
        if (type) params.append('type', type)
        if (period) params.append('period', period)
        if (days) params.append('days', days)
        return request('/analytics/trends' + (params.toString() ? '?' + params.toString() : ''))
    },
    getAnomalies: () => request('/analytics/anomalies'),
    
    // 移动端专属功能
    checkLocation: (data) => request('/location/check', { method: 'POST', body: JSON.stringify(data) }),
    saveLocation: (data) => request('/location/save', { method: 'POST', body: JSON.stringify(data) }),
    createLocationReminder: (reminderId, locationId) => request('/location/reminder', { method: 'POST', body: JSON.stringify({ reminder_id: reminderId, location_id: locationId }) }),
    getLocationSuggestions: (lat, lon, radius) => request(`/location/suggestions?lat=${lat}&lon=${lon}&radius=${radius || 1000}`),
    saveSensorData: (data) => request('/sensor/data', { method: 'POST', body: JSON.stringify(data) }),
    getSensorData: (type, days, limit) => {
        const params = new URLSearchParams()
        params.append('type', type)
        if (days) params.append('days', days)
        if (limit) params.append('limit', limit)
        return request('/sensor/data?' + params.toString())
    },
    getSensorStats: (type, days) => {
        const params = new URLSearchParams()
        params.append('type', type)
        if (days) params.append('days', days)
        return request('/sensor/stats?' + params.toString())
    },
    
    // 保留旧接口以兼容（已废弃，建议使用 imageRecognize）
    ocrUpload: (file) => {
        const fd = new FormData();
        fd.append('file', file);
        return request('/ocr', { method: 'POST', body: fd });
    },

    // Chat agent
    chatAgent: (query, provider = '', model = '', threadId = 0) =>
        request('/chat/agent', { method: 'POST', body: JSON.stringify({ query, provider, model, thread_id: threadId }) }),
    // Chat agent stream (SSE)
    chatAgentStream: (query, provider = '', model = '', threadId = 0, onEvent) => {
        return new Promise((resolve, reject) => {
            const API_BASE = import.meta.env?.VITE_API_BASE || '/api';
            
            // 添加认证 Token
            const token = localStorage.getItem('auth_token');
            const headers = {
                'Content-Type': 'application/json',
            };
            if (token) {
                headers['Authorization'] = `Bearer ${token}`;
            }
            
            // 使用 fetch + ReadableStream 处理 SSE（因为 EventSource 不支持 POST）
            fetch(`${API_BASE}/chat/agent/stream`, {
                method: 'POST',
                headers,
                body: JSON.stringify({ query, provider, model, thread_id: threadId }),
            }).then(response => {
                if (!response.ok) {
                    return response.json().then(err => {
                        throw new Error(err.err || `HTTP error! status: ${response.status}`);
                    });
                }
                
                const reader = response.body.getReader();
                const decoder = new TextDecoder();
                let buffer = '';
                let currentEvent = '';
                
                function processStream() {
                    reader.read().then(({ done, value }) => {
                        if (done) {
                            resolve();
                            return;
                        }
                        
                        buffer += decoder.decode(value, { stream: true });
                        const lines = buffer.split('\n');
                        buffer = lines.pop() || ''; // 保留最后一个不完整的行
                        
                        for (let i = 0; i < lines.length; i++) {
                            const line = lines[i];
                            
                            if (line.startsWith('event: ')) {
                                currentEvent = line.substring(7).trim();
                            } else if (line.startsWith('data: ')) {
                                const data = line.substring(6);
                                try {
                                    const json = JSON.parse(data);
                                    if (onEvent) {
                                        onEvent(currentEvent, json);
                                    }
                                } catch (e) {
                                    console.error('Parse SSE data error:', e, data);
                                }
                                currentEvent = '';
                            } else if (line.trim() === '') {
                                // 空行表示一个事件结束
                                currentEvent = '';
                            }
                        }
                        
                        processStream();
                    }).catch(reject);
                }
                
                processStream();
            }).catch(reject);
        });
    },
    chatAsk: (query, useLLM = false, provider = '', model = '', threadId = 0) =>
        request('/chat/ask', { method: 'POST', body: JSON.stringify({ query, use_llm: useLLM, provider, model, thread_id: threadId }) }),

    // Suggestions stream (SSE) - 使用fetch + ReadableStream（支持自定义Header）
    suggestionsStream: (onEvent, onError) => {
        return new Promise((resolve, reject) => {
            const API_BASE = import.meta.env?.VITE_API_BASE || '/api';
            
            // 添加认证 Token
            const token = localStorage.getItem('auth_token');
            const headers = {};
            if (token) {
                headers['Authorization'] = `Bearer ${token}`;
            }
            
            // 使用 fetch + ReadableStream 处理 SSE（因为 EventSource 不支持自定义 Header）
            fetch(`${API_BASE}/suggestions/stream`, {
                method: 'GET',
                headers,
            }).then(response => {
                if (!response.ok) {
                    return response.json().then(err => {
                        throw new Error(err.err || `HTTP error! status: ${response.status}`);
                    });
                }
                
                const reader = response.body.getReader();
                const decoder = new TextDecoder();
                let buffer = '';
                let currentEvent = '';
                
                function processStream() {
                    reader.read().then(({ done, value }) => {
                        if (done) {
                            resolve();
                            return;
                        }
                        
                        buffer += decoder.decode(value, { stream: true });
                        const lines = buffer.split('\n');
                        buffer = lines.pop() || ''; // 保留最后一个不完整的行
                        
                        for (let i = 0; i < lines.length; i++) {
                            const line = lines[i];
                            
                            if (line.startsWith('event: ')) {
                                currentEvent = line.substring(7).trim();
                            } else if (line.startsWith('data: ')) {
                                const data = line.substring(6);
                                try {
                                    const json = JSON.parse(data);
                                    if (onEvent) {
                                        onEvent(currentEvent, json);
                                    }
                                } catch (e) {
                                    console.error('Parse SSE data error:', e, data);
                                }
                                currentEvent = '';
                            } else if (line.trim() === '') {
                                // 空行表示一个事件结束
                                currentEvent = '';
                            }
                        }
                        
                        processStream();
                    }).catch(err => {
                        if (onError) onError(err);
                        reject(err);
                    });
                }
                
                processStream();
            }).catch(err => {
                if (onError) onError(err);
                reject(err);
            });
        });
    },

    chatThreadsList:   ()           => request('/chat/threads'),
    chatThreadsCreate: (title='')   => request('/chat/threads', { method:'POST', body: JSON.stringify({ title }) }),
    chatThreadsRename: (id,title)   => request(`/chat/threads/${id}`, { method:'PATCH', body: JSON.stringify({ title }) }),
    chatThreadsDelete: (id)         => request(`/chat/threads/${id}`, { method:'DELETE' }),
    chatMessagesList:  (threadId)   => request(`/chat/threads/${threadId}/messages`),
    
    // 消息编辑和删除
    chatMessageEdit:   (id, content) => request(`/chat/messages/${id}`, { method:'PATCH', body: JSON.stringify({ content }) }),
    chatMessageDelete:  (id)         => request(`/chat/messages/${id}`, { method:'DELETE' }),
    chatMessageRestore: (id)         => request(`/chat/messages/${id}/restore`, { method:'POST' }),
    chatMessagesBatchDelete: (ids)   => request('/chat/messages/batch-delete', { method:'POST', body: JSON.stringify({ message_ids: ids }) }),
    
    // 建议和预测
    getSuggestions: (limit = 10) => request(`/suggestions?limit=${limit}`),
    getContextualSuggestions: (limit = 10, includeAnomalies = true, includePredictions = true) => 
        request(`/suggestions/contextual?limit=${limit}&include_anomalies=${includeAnomalies}&include_predictions=${includePredictions}`),
    getSuggestionContext: () => request('/suggestions/context'),
    getSuggestionPreferences: () => request('/suggestions/preferences'),
    updateSuggestionPreferences: (prefs) => request('/suggestions/preferences', { method: 'PUT', body: JSON.stringify(prefs) }),
    
    // 模式预测
    getPatterns: () => request('/patterns'),
    getPatternPredictions: (days = 7) => request(`/patterns/predictions?days=${days}`),
    generatePredictions: (daysAhead = 7) => request('/patterns/generate-predictions', { method: 'POST', body: JSON.stringify({ days_ahead: daysAhead }) }),
    recordPatternOccurred: (patternId, occurred) => request(`/patterns/${patternId}/occurred`, { method: 'POST', body: JSON.stringify({ occurred }) }),
    getPatternAccuracy: (patternId) => request(`/patterns/${patternId}/accuracy`),
    createPattern: (pattern) => request('/patterns', { method: 'POST', body: JSON.stringify(pattern) }),
    updatePattern: (patternId, updates) => request(`/patterns/${patternId}`, { method: 'PATCH', body: JSON.stringify(updates) }),
    deletePattern: (patternId) => request(`/patterns/${patternId}`, { method: 'DELETE' }),
    
    // 认证相关
    register: (username, email, password) =>
        request('/auth/register', { method: 'POST', body: JSON.stringify({ username, email, password }) }),
    login: (username, password) =>
        request('/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
    getMe: () => request('/auth/me'),
    refreshToken: () => request('/auth/refresh', { method: 'POST' }),
    logout: () => {
        localStorage.removeItem('auth_token')
        localStorage.removeItem('auth_user')
        return request('/auth/logout', { method: 'POST' })
    },

    chatThreads: () =>
        request('/chat/threads'),
    chatNewThread: (title = '') =>
        request('/chat/threads', { method: 'POST', body: JSON.stringify({ title }) }),
    chatRenameThread: (id, title) =>
        request(`/chat/threads/${id}`, { method: 'PATCH', body: JSON.stringify({ title }) }),
    chatDeleteThread: (id) =>
        request(`/chat/threads/${id}`, { method: 'DELETE' }),
    chatMessages: (id) =>
        request(`/chat/threads/${id}/messages`),

    // —— 知识图谱 —— //
    graphCreateEdge: (payload) => request('/graph/edge', { method: 'POST', body: JSON.stringify(payload) }),
    graphEgo: (type, id, depth = 2, limit = 800) =>
        request(`/graph/ego?type=${encodeURIComponent(type)}&id=${id}&depth=${depth}&limit=${limit}`),
    graphFindPerson: (name) =>
        request(`/graph/person?name=${encodeURIComponent(name)}`),
    timeline: (qs = '') => request('/timeline' + (qs || '')),
    promisesOverview: () => request('/promises/overview'),
    digestSend: (range = 'weekly') => request(`/digest/send?range=${range}`, { method:'POST' }),
    settingsGet: () => request('/settings'),
    settingsUpdate: (kv) => request('/settings', { method:'PUT', body: JSON.stringify(kv) }),
    rotateIcsToken: () => request('/settings/rotate-ics-token', { method:'POST' }),
    promiseUpdate: (id, payload) => request(`/promises/${id}`, { method:'PATCH', body: JSON.stringify(payload) }),
    peopleBatch: (ids=[]) => request(`/people/batch?ids=${ids.join(',')}`),
    // 保留旧接口以兼容（已废弃，建议使用 imageRecognize）
    chatshotImport: (formData) => request('/chatshots/import', { method: 'POST', body: formData }),

    // Knowledge Center
    knowledgeDaily: (dateStr) =>
        request('/knowledge/daily' + (dateStr ? ('?date=' + encodeURIComponent(dateStr)) : '')),
    knowledgeSummaries: () =>
        request('/knowledge/summaries'),
    knowledgeSearch: (q) =>
        request('/knowledge/search?q=' + encodeURIComponent(q)),

    // Review System
    reviewCreateCard: (payload) => request('/review/cards', { method: 'POST', body: JSON.stringify(payload) }),
    reviewListCards: (params = '') => request('/review/cards' + (params || '')),
    reviewGetCard: (id) => request(`/review/cards/${id}`),
    reviewUpdateCard: (id, payload) => request(`/review/cards/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
    reviewDeleteCard: (id) => request(`/review/cards/${id}`, { method: 'DELETE' }),
    reviewGetDue: (limit = 20) => request(`/review/due?limit=${limit}`),
    reviewSubmit: (payload) => request('/review/submit', { method: 'POST', body: JSON.stringify(payload) }),
    reviewStartSession: () => request('/review/session/start', { method: 'POST' }),
    reviewEndSession: (id, payload) => request(`/review/session/${id}/end`, { method: 'POST', body: JSON.stringify(payload) }),
    reviewStats: () => request('/review/stats'),
    reviewCardHistory: (id, limit = 20) => request(`/review/cards/${id}/history?limit=${limit}`),
    reviewGenerateFromNote: (noteId) => request(`/review/cards/from-note/${noteId}`, { method: 'POST' }),
    getReviewItems: (params = '') => request('/review/due' + (params || '')),
    
    // 小组件数据
    getWidgetData: (type) => request(`/widgets/${type}`),
    
    // 推送通知
    registerPushDevice: (payload) => request('/push/device/register', { method: 'POST', body: JSON.stringify(payload) }),
    unregisterPushDevice: (payload) => request('/push/device/unregister', { method: 'POST', body: JSON.stringify(payload) }),
    listPushDevices: () => request('/push/device/list'),
    sendPushNotification: (payload) => request('/push/send', { method: 'POST', body: JSON.stringify(payload) }),
    listPushNotifications: (limit) => request(`/push/notifications${limit ? '?limit=' + limit : ''}`),
    getVAPIDKey: () => request('/push/vapid-key'),
    
    // 语音指令
    voiceCommand: (text) => request('/voice/command', { method: 'POST', body: JSON.stringify({ text }) }),
    listVoiceCommands: (limit) => request(`/voice/commands${limit ? '?limit=' + limit : ''}`),
    
    // 位置追踪
    updateLocation: (location) => request('/location/save', { 
      method: 'POST', 
      body: JSON.stringify({
        latitude: location.latitude,
        longitude: location.longitude,
        address: location.address,
        name: location.name,
        type: location.type || 'tracking',
      })
    }),
    checkLocation: (location) => request('/location/check', { 
      method: 'POST', 
      body: JSON.stringify({
        latitude: location.latitude,
        longitude: location.longitude,
      })
    }),
    saveLocation: (location) => request('/location/save', { 
      method: 'POST', 
      body: JSON.stringify(location)
    }),
    createLocationReminder: (reminderId, locationId) => request('/location/reminder', { 
      method: 'POST', 
      body: JSON.stringify({
        reminder_id: reminderId,
        location_id: locationId,
      })
    }),
    listLocationReminders: () => request('/location/reminders'),
    deleteLocationReminder: (id) => request(`/location/reminder/${id}`, { method: 'DELETE' }),
    getLocationSuggestions: (lat, lon, radius) => request(`/location/suggestions?lat=${lat}&lon=${lon}&radius=${radius || 1000}`),
    geocode: (lat, lon) => request(`/location/geocode?lat=${lat}&lon=${lon}`), // 逆地理编码：经纬度转地址
    
    // 地图服务 API
    forwardGeocode: (address) => request(`/location/forward-geocode?address=${encodeURIComponent(address)}`), // 地理编码：地址转经纬度
    searchPlace: (keyword, lat, lon, radius) => {
        const params = new URLSearchParams()
        params.append('keyword', keyword)
        if (lat && lon) {
            params.append('lat', lat)
            params.append('lon', lon)
        }
        if (radius) params.append('radius', radius)
        return request(`/location/search-place?${params.toString()}`)
    },
    routePlanning: (originLat, originLon, destLat, destLon, mode = 'driving') => {
        const params = new URLSearchParams()
        params.append('origin_lat', originLat)
        params.append('origin_lon', originLon)
        params.append('dest_lat', destLat)
        params.append('dest_lon', destLon)
        params.append('mode', mode)
        return request(`/location/route?${params.toString()}`)
    },
    nearbySearch: (lat, lon, keyword, radius) => {
        const params = new URLSearchParams()
        params.append('lat', lat)
        params.append('lon', lon)
        if (keyword) params.append('keyword', keyword)
        if (radius) params.append('radius', radius)
        return request(`/location/nearby?${params.toString()}`)
    },
};


export default api
export { request, API_BASE }
