package com.exobrain.app.ui.navigation

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import com.exobrain.app.ui.screen.*

/**
 * 页面转场动画配置
 * 进入：淡入 + 从右侧滑入（300ms）
 * 退出：淡出 + 向左侧滑出（300ms）
 */
private fun slideInHorizontallyWithFade(
    initialOffsetX: Int = 300
): EnterTransition {
    return slideInHorizontally(
        initialOffsetX = { initialOffsetX },
        animationSpec = tween(300)
    ) + fadeIn(animationSpec = tween(300))
}

private fun slideOutHorizontallyWithFade(
    targetOffsetX: Int = -300
): ExitTransition {
    return slideOutHorizontally(
        targetOffsetX = { targetOffsetX },
        animationSpec = tween(300)
    ) + fadeOut(animationSpec = tween(300))
}

@Composable
fun NavGraph(
    navController: NavHostController,
    startDestination: String = Screen.Login.route,
    modifier: Modifier = Modifier
) {
    NavHost(
        navController = navController,
        startDestination = startDestination,
        modifier = modifier,
        enterTransition = { slideInHorizontallyWithFade() },
        exitTransition = { slideOutHorizontallyWithFade() },
        popEnterTransition = { slideInHorizontallyWithFade(initialOffsetX = -300) },
        popExitTransition = { slideOutHorizontallyWithFade(targetOffsetX = 300) }
    ) {
        composable(Screen.Login.route) {
            LoginScreen(
                onLoginSuccess = {
                    navController.navigate(Screen.Dashboard.route) {
                        popUpTo(Screen.Login.route) { inclusive = true }
                    }
                }
            )
        }
        
        composable(Screen.Dashboard.route) {
            DashboardScreen(
                onLogout = {
                    navController.navigate(Screen.Login.route) {
                        popUpTo(0) { inclusive = true }
                    }
                },
                onNavigateToNotes = { navController.navigate(Screen.Notes.route) },
                onNavigateToReminders = { navController.navigate(Screen.Reminders.route) },
                onNavigateToChat = { navController.navigate(Screen.Chat.route) },
                onNavigateToPeople = { navController.navigate(Screen.People.route) },
                onNavigateToSearch = { navController.navigate(Screen.Search.route) },
                onNavigateToImageRecognize = { navController.navigate(Screen.ImageRecognize.route) },
                onNavigateToSettings = { navController.navigate(Screen.Settings.route) },
                onNavigateToPromises = { navController.navigate(Screen.Promises.route) },
                onNavigateToTimeline = { navController.navigate(Screen.Timeline.route) },
                onNavigateToKnowledgeCenter = { navController.navigate(Screen.KnowledgeCenter.route) },
                onNavigateToReview = { navController.navigate(Screen.Review.route) },
                onNavigateToHabits = { navController.navigate(Screen.Habits.route) },
                onNavigateToAnalytics = { navController.navigate(Screen.Analytics.route) },
                onNavigateToVoiceNote = { navController.navigate(Screen.VoiceNote.route) },
                onNavigateToGraph = { navController.navigate(Screen.Graph.route) },
                onNavigateToMap = { navController.navigate(Screen.Map.route) },
                onNavigateToCalendar = { navController.navigate("calendar") },
                onNavigateToFolders = { navController.navigate(Screen.Folders.route) },
                onNavigateToWorkflows = { navController.navigate(Screen.Workflows.route) },
                onNavigateToVoiceCommand = { navController.navigate(Screen.VoiceCommand.route) },
                onNavigateToNoteDetail = { noteId -> navController.navigate("note_detail/$noteId") },
                onNavigateToReminderDetail = { reminderId -> navController.navigate("reminder_detail/$reminderId") },
                onNavigateToPersonDetail = { personId -> navController.navigate("person_detail/$personId") }
            )
        }
        
        composable(Screen.Notes.route) {
            NotesScreen(
                onNavigateBack = { /* 底部导航栏页面不需要返回 */ },
                onNoteClick = { noteId ->
                    navController.navigate("note_detail/$noteId")
                }
            )
        }
        
        composable("note_detail/{noteId}") { backStackEntry ->
            val noteId = backStackEntry.arguments?.getString("noteId")?.toLongOrNull() ?: 0L
            val context = androidx.compose.ui.platform.LocalContext.current
            // 延迟初始化数据库，避免阻塞主线程
            var database by remember { mutableStateOf<com.exobrain.app.data.local.database.ExobrainDatabase?>(null) }
            var noteViewModel by remember { mutableStateOf<com.exobrain.app.ui.viewmodel.NoteViewModel?>(null) }
            
            LaunchedEffect(Unit) {
                kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
                    database = com.exobrain.app.data.local.database.ExobrainDatabase.getDatabase(context)
                    database?.let { db ->
                        noteViewModel = com.exobrain.app.ui.viewmodel.NoteViewModel(
                            com.exobrain.app.data.repository.NoteRepository(database = db),
                            context
                        )
                    }
                }
            }
            
            val currentViewModel = noteViewModel
            if (currentViewModel != null) {
                NoteDetailScreen(
                    noteId = noteId,
                    onNavigateBack = { navController.popBackStack() },
                    onEdit = { note ->
                        // 编辑笔记
                        navController.popBackStack()
                    },
                    onNoteClick = { linkedNoteId ->
                        navController.navigate("note_detail/$linkedNoteId")
                    },
                    noteViewModel = currentViewModel
                )
            } else {
                // 显示加载指示器
                Box(
                    modifier = androidx.compose.ui.Modifier.fillMaxSize(),
                    contentAlignment = androidx.compose.ui.Alignment.Center
                ) {
                    CircularProgressIndicator()
                }
            }
        }
        
        composable(Screen.Reminders.route) {
            RemindersScreen(
                onNavigateBack = { /* 底部导航栏页面不需要返回 */ }
            )
        }
        
        composable("reminder_detail/{reminderId}") { backStackEntry ->
            val reminderId = backStackEntry.arguments?.getString("reminderId")?.toLongOrNull() ?: 0L
            val context = androidx.compose.ui.platform.LocalContext.current
            // 延迟初始化数据库，避免阻塞主线程
            var database by remember { mutableStateOf<com.exobrain.app.data.local.database.ExobrainDatabase?>(null) }
            var reminderViewModel by remember { mutableStateOf<com.exobrain.app.ui.viewmodel.ReminderViewModel?>(null) }
            
            LaunchedEffect(Unit) {
                kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
                    database = com.exobrain.app.data.local.database.ExobrainDatabase.getDatabase(context)
                    database?.let { db ->
                        reminderViewModel = com.exobrain.app.ui.viewmodel.ReminderViewModel(
                            com.exobrain.app.data.repository.ReminderRepository(database = db)
                        )
                    }
                }
            }
            
            val currentViewModel = reminderViewModel
            if (currentViewModel != null) {
                ReminderDetailScreen(
                    reminderId = reminderId,
                    onNavigateBack = { navController.popBackStack() },
                    onEdit = { reminder ->
                        // 编辑提醒
                        navController.popBackStack()
                    },
                    reminderViewModel = currentViewModel
                )
            } else {
                // 显示加载指示器
                Box(
                    modifier = androidx.compose.ui.Modifier.fillMaxSize(),
                    contentAlignment = androidx.compose.ui.Alignment.Center
                ) {
                    CircularProgressIndicator()
                }
            }
        }
        
        composable(Screen.Chat.route) {
            ChatScreen(
                onNavigateBack = { /* 底部导航栏页面不需要返回 */ }
            )
        }
        
        composable(Screen.People.route) {
            PeopleScreen(
                onNavigateBack = { navController.popBackStack() },
                onPersonClick = { personId ->
                    navController.navigate("person_detail/$personId")
                }
            )
        }
        
        composable("person_detail/{personId}") { backStackEntry ->
            val personId = backStackEntry.arguments?.getString("personId")?.toLongOrNull() ?: 0L
            val personDetailViewModel = remember {
                com.exobrain.app.ui.viewmodel.PersonDetailViewModel()
            }
            PersonDetailScreen(
                personId = personId,
                onNavigateBack = { navController.popBackStack() },
                onEdit = { person ->
                    // 编辑联系人
                    navController.popBackStack()
                },
                personDetailViewModel = personDetailViewModel
            )
        }
        
        composable(Screen.Search.route) {
            SearchScreen(
                onNavigateBack = { navController.popBackStack() },
                onNoteClick = { noteId ->
                    navController.navigate("note_detail/$noteId")
                },
                onReminderClick = { reminderId ->
                    navController.navigate("reminder_detail/$reminderId")
                },
                onPersonClick = { personId ->
                    navController.navigate("person_detail/$personId")
                }
            )
        }
        
        composable(Screen.ImageRecognize.route) {
            ImageRecognizeScreen(
                onNavigateBack = { navController.popBackStack() },
                onNavigateToPersonDetail = { personId -> navController.navigate("person_detail/$personId") },
                onNavigateToNoteDetail = { noteId -> navController.navigate("note_detail/$noteId") }
            )
        }
        
        composable(Screen.Profile.route) {
            ProfileScreen(
                onNavigateToSettings = { navController.navigate(Screen.Settings.route) },
                onNavigateToAnalytics = { navController.navigate(Screen.Analytics.route) },
                onNavigateToHabits = { navController.navigate(Screen.Habits.route) },
                onNavigateToReview = { navController.navigate(Screen.Review.route) },
                onNavigateToKnowledgeCenter = { navController.navigate(Screen.KnowledgeCenter.route) },
                onNavigateToGraph = { navController.navigate(Screen.Graph.route) },
                onNavigateToPeople = { navController.navigate(Screen.People.route) },
                onNavigateToPromises = { navController.navigate(Screen.Promises.route) },
                onNavigateToTimeline = { navController.navigate(Screen.Timeline.route) },
                onNavigateToImageRecognize = { navController.navigate(Screen.ImageRecognize.route) },
                onNavigateToEditProfile = { navController.navigate("edit_profile") },
                onNavigateToAbout = { navController.navigate("about") },
                onLogout = {
                    navController.navigate(Screen.Login.route) {
                        popUpTo(0) { inclusive = true }
                    }
                }
            )
        }
        
        composable("edit_profile") {
            EditProfileScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable("about") {
            AboutScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable(Screen.Settings.route) {
            SettingsScreen(
                onNavigateBack = { navController.popBackStack() },
                onLogout = {
                    navController.navigate(Screen.Login.route) {
                        popUpTo(0) { inclusive = true }
                    }
                },
                onNavigateToTags = { navController.navigate(Screen.Tags.route) },
                onNavigateToSuggestionPreferences = { 
                    navController.navigate("suggestion_preferences") 
                }
            )
        }
        
        composable("suggestion_preferences") {
            SuggestionPreferencesScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable(Screen.Folders.route) {
            FoldersScreen(
                onNavigateBack = { navController.popBackStack() },
                onFolderClick = { folderId ->
                    if (folderId == 0L) {
                        navController.navigate(Screen.Notes.route)
                    } else {
                        navController.navigate("folder_notes/$folderId")
                    }
                }
            )
        }
        
        composable("folder_notes/{folderId}") { backStackEntry ->
            val folderId = backStackEntry.arguments?.getString("folderId")?.toLongOrNull() ?: 0L
            val folderViewModel = remember { com.exobrain.app.ui.viewmodel.FolderViewModel() }
            val folders by folderViewModel.folders.collectAsState()
            
            LaunchedEffect(Unit) {
                folderViewModel.loadFolders()
            }
            
            val folder = folders.find { it.id == folderId }
            val folderName = folder?.name ?: "文件夹"
            
            FolderNotesScreen(
                folderId = folderId,
                folderName = folderName,
                onNavigateBack = { navController.popBackStack() },
                onNoteClick = { noteId ->
                    navController.navigate("note_detail/$noteId")
                }
            )
        }
        
        composable("calendar") {
            CalendarScreen(
                onNavigateBack = { navController.popBackStack() },
                onReminderClick = { reminderId ->
                    navController.navigate("reminder_detail/$reminderId")
                }
            )
        }
        
        composable(Screen.Promises.route) {
            PromisesScreen(
                onNavigateBack = { navController.popBackStack() },
                onPersonClick = { personId ->
                    navController.navigate("person_detail/$personId")
                }
            )
        }
        
        composable(Screen.Timeline.route) {
            TimelineScreen(
                onNavigateBack = { navController.popBackStack() },
                onNoteClick = { noteId ->
                    navController.navigate("note_detail/$noteId")
                },
                onReminderClick = { reminderId ->
                    navController.navigate("reminder_detail/$reminderId")
                }
            )
        }
        
        composable(Screen.KnowledgeCenter.route) {
            KnowledgeCenterScreen(
                onNavigateBack = { navController.popBackStack() },
                onItemClick = { id, type ->
                    when (type) {
                        "note" -> navController.navigate("note_detail/$id")
                        "reminder" -> navController.navigate("reminder_detail/$id")
                        // 其他类型可以后续添加
                    }
                }
            )
        }
        
        composable(Screen.Review.route) {
            ReviewScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable(Screen.Habits.route) {
            HabitsScreen(
                onNavigateBack = { navController.popBackStack() },
                onNoteClick = { noteId -> navController.navigate("note_detail/$noteId") },
                onPersonClick = { personId -> navController.navigate("person_detail/$personId") },
                onReminderClick = { navController.navigate(Screen.Reminders.route) }
            )
        }
        
        composable(Screen.Analytics.route) {
            AnalyticsScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable(Screen.VoiceNote.route) {
            VoiceNoteScreen(
                onNavigateBack = { navController.popBackStack() },
                onNoteClick = { noteId -> navController.navigate("note_detail/$noteId") }
            )
        }
        
        composable(Screen.Graph.route) {
            GraphScreen(
                onNavigateBack = { navController.popBackStack() },
                onNodeClick = { type, id ->
                    when (type) {
                        "person" -> navController.navigate("person_detail/$id")
                        "note" -> navController.navigate("note_detail/$id")
                        "reminder" -> navController.navigate("reminder_detail/$id")
                    }
                }
            )
        }
        
        composable(Screen.Map.route) {
            com.exobrain.app.ui.screen.MapScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable(Screen.Workflows.route) {
            WorkflowsScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable(Screen.VoiceCommand.route) {
            VoiceCommandScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
        
        composable(Screen.Tags.route) {
            TagsScreen(
                onNavigateBack = { navController.popBackStack() }
            )
        }
    }
}

sealed class Screen(val route: String) {
    object Login : Screen("login")
    object Dashboard : Screen("dashboard")
    object Notes : Screen("notes")
    object Reminders : Screen("reminders")
    object Chat : Screen("chat")
    object Profile : Screen("profile")  // 新增：我的页面
    object People : Screen("people")
    object Search : Screen("search")
    object ImageRecognize : Screen("image_recognize")
    object Settings : Screen("settings")
    object Promises : Screen("promises")
    object Timeline : Screen("timeline")
    object KnowledgeCenter : Screen("knowledge")
    object Review : Screen("review")
    object Habits : Screen("habits")
    object Analytics : Screen("analytics")
    object VoiceNote : Screen("voice_note")
    object Graph : Screen("graph")
    object Map : Screen("map")
    object Folders : Screen("folders")
    object Workflows : Screen("workflows")
    object VoiceCommand : Screen("voice_command")
    object Tags : Screen("tags")
    
    // 底部导航栏的主要路由
    val isBottomNavRoute: Boolean
        get() = route in listOf("dashboard", "notes", "reminders", "chat", "profile")
}

