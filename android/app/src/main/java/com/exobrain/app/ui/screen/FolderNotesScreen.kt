package com.exobrain.app.ui.screen

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Note
import com.exobrain.app.data.repository.NoteRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.viewmodel.NoteViewModel
import androidx.compose.ui.platform.LocalContext

@Composable
fun FolderNotesScreen(
    folderId: Long,
    folderName: String,
    onNavigateBack: () -> Unit,
    onNoteClick: (Long) -> Unit
) {
    val context = LocalContext.current
    val database = com.exobrain.app.data.local.database.ExobrainDatabase.getDatabase(context)
    val noteViewModel = remember {
        NoteViewModel(
            NoteRepository(database = database),
            context
        )
    }
    
    val notes by noteViewModel.notes.collectAsState()
    val uiState by noteViewModel.uiState.collectAsState()
    
    LaunchedEffect(folderId) {
        noteViewModel.loadNotes(refresh = true)
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(folderName) },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { paddingValues ->
        when (uiState) {
            is com.exobrain.app.ui.viewmodel.NoteUiState.Loading -> {
                LoadingState(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(paddingValues)
                )
            }
            is com.exobrain.app.ui.viewmodel.NoteUiState.Error -> {
                ErrorState(
                    message = (uiState as com.exobrain.app.ui.viewmodel.NoteUiState.Error).message,
                    onRetry = { noteViewModel.loadNotes(refresh = true) },
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(paddingValues)
                )
            }
            else -> {
                val folderNotes = notes.filter { it.folderId == folderId }
                
                if (folderNotes.isEmpty()) {
                    EmptyState(
                        message = "该文件夹下暂无笔记",
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(paddingValues)
                    )
                } else {
                    LazyColumn(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(paddingValues),
                        contentPadding = PaddingValues(16.dp),
                        verticalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        items(folderNotes, key = { it.id }) { note ->
                            NoteItem(
                                note = note,
                                onClick = { onNoteClick(note.id) }
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun NoteItem(
    note: Note,
    onClick: () -> Unit
) {
    StyledCard(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Text(
                text = note.title,
                style = MaterialTheme.typography.titleMedium
            )
            if (note.raw.isNotBlank()) {
                Text(
                    text = note.raw.take(100) + if (note.raw.length > 100) "..." else "",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

