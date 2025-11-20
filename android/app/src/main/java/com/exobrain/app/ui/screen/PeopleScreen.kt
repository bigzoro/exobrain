package com.exobrain.app.ui.screen

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.Person
import com.exobrain.app.data.repository.PersonRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.component.StyledCard
import com.exobrain.app.ui.component.StyledOutlinedTextField
import com.exobrain.app.ui.component.StyledPrimaryButton
import com.exobrain.app.ui.component.StyledTopAppBarDefaults
import com.exobrain.app.ui.viewmodel.PeopleViewModel

@Composable
fun PeopleScreen(
    onNavigateBack: () -> Unit,
    onPersonClick: (Long) -> Unit = {},
    peopleViewModel: PeopleViewModel = remember {
        PeopleViewModel(PersonRepository())
    }
) {
    val uiState by peopleViewModel.uiState.collectAsState()
    val people by peopleViewModel.people.collectAsState()
    var searchQuery by remember { mutableStateOf("") }
    
    LaunchedEffect(searchQuery) {
        if (searchQuery.isBlank()) {
            peopleViewModel.loadPeople()
        } else {
            peopleViewModel.searchPeople(searchQuery)
        }
    }
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("联系人") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                },
                colors = StyledTopAppBarDefaults.topAppBarColors
            )
        }
    ) { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
        ) {
            // 搜索框
            StyledOutlinedTextField(
                value = searchQuery,
                onValueChange = { searchQuery = it },
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp),
                placeholder = { Text("搜索联系人...") },
                leadingIcon = {
                    Icon(Icons.Default.Search, contentDescription = null)
                },
                singleLine = true
            )
            
            // 联系人列表
            when (uiState) {
                is com.exobrain.app.ui.viewmodel.PeopleUiState.Loading -> {
                    LoadingState(
                        modifier = Modifier.weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.PeopleUiState.Error -> {
                    ErrorState(
                        message = (uiState as com.exobrain.app.ui.viewmodel.PeopleUiState.Error).message,
                        onRetry = { peopleViewModel.loadPeople() },
                        modifier = Modifier.weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.PeopleUiState.Success -> {
                    if (people.isEmpty()) {
                        EmptyState(
                            message = if (searchQuery.isBlank()) "暂无联系人" else "未找到相关联系人",
                            icon = Icons.Default.Person,
                            modifier = Modifier.weight(1f)
                        )
                    } else {
                        LazyColumn(
                            modifier = Modifier.weight(1f),
                            contentPadding = PaddingValues(horizontal = 16.dp),
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            items(
                                items = people,
                                key = { it.id }
                            ) { person ->
                                AnimatedVisibility(
                                    visible = true,
                                    enter = slideInVertically(
                                        initialOffsetY = { it / 2 },
                                        animationSpec = tween(300)
                                    ) + fadeIn(animationSpec = tween(300)),
                                    exit = slideOutVertically(
                                        targetOffsetY = { -it / 2 },
                                        animationSpec = tween(200)
                                    ) + fadeOut(animationSpec = tween(200))
                                ) {
                                    PersonItem(
                                        person = person,
                                        onClick = { onPersonClick(person.id) }
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun PersonItem(
    person: Person,
    onClick: () -> Unit
) {
    StyledCard(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(16.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(
                imageVector = Icons.Default.Person,
                contentDescription = null,
                modifier = Modifier.size(48.dp),
                tint = MaterialTheme.colorScheme.primary
            )
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = person.name,
                    style = MaterialTheme.typography.titleMedium
                )
                if (person.birthday != null) {
                    Text(
                        text = "生日: ${person.birthday}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
        }
    }
}

