package com.exobrain.app.ui.screen

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.exobrain.app.data.model.GraphNode
import com.exobrain.app.data.model.GraphEdge
import com.exobrain.app.data.repository.GraphRepository
import com.exobrain.app.ui.component.EmptyState
import com.exobrain.app.ui.component.ErrorState
import com.exobrain.app.ui.component.LoadingState
import com.exobrain.app.ui.viewmodel.GraphViewModel

@Composable
fun GraphScreen(
    onNavigateBack: () -> Unit,
    onNodeClick: (String, Long) -> Unit = { _, _ -> },
    graphViewModel: GraphViewModel = remember {
        GraphViewModel(GraphRepository())
    }
) {
    var seedType by remember { mutableStateOf("person") }
    var seedName by remember { mutableStateOf("") }
    var seedId by remember { mutableStateOf("") }
    var depth by remember { mutableStateOf(2) }
    
    val uiState by graphViewModel.uiState.collectAsState()
    val nodes by graphViewModel.nodes.collectAsState()
    val edges by graphViewModel.edges.collectAsState()
    val selectedNode by graphViewModel.selectedNode.collectAsState()
    
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("知识图谱") },
                navigationIcon = {
                    IconButton(onClick = onNavigateBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "返回")
                    }
                }
            )
        }
    ) { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
        ) {
            // 控制面板
            Card(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp)
            ) {
                Column(
                    modifier = Modifier.padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        var typeExpanded by remember { mutableStateOf(false) }
                        ExposedDropdownMenuBox(
                            expanded = typeExpanded,
                            onExpandedChange = { typeExpanded = !typeExpanded }
                        ) {
                            OutlinedTextField(
                                value = when (seedType) {
                                    "person" -> "人物"
                                    "note" -> "笔记"
                                    "reminder" -> "提醒"
                                    else -> seedType
                                },
                                onValueChange = {},
                                readOnly = true,
                                label = { Text("类型") },
                                trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = typeExpanded) },
                                modifier = Modifier.menuAnchor().weight(1f)
                            )
                            ExposedDropdownMenu(
                                expanded = typeExpanded,
                                onDismissRequest = { typeExpanded = false }
                            ) {
                                DropdownMenuItem(
                                    text = { Text("人物") },
                                    onClick = {
                                        seedType = "person"
                                        typeExpanded = false
                                    }
                                )
                                DropdownMenuItem(
                                    text = { Text("笔记") },
                                    onClick = {
                                        seedType = "note"
                                        typeExpanded = false
                                    }
                                )
                                DropdownMenuItem(
                                    text = { Text("提醒") },
                                    onClick = {
                                        seedType = "reminder"
                                        typeExpanded = false
                                    }
                                )
                            }
                        }
                        
                        OutlinedTextField(
                            value = seedName,
                            onValueChange = { seedName = it },
                            label = { Text("姓名") },
                            modifier = Modifier.weight(2f),
                            singleLine = true
                        )
                        
                        if (seedType == "person") {
                            Button(
                                onClick = {
                                    if (seedName.isNotBlank()) {
                                        graphViewModel.findPersonByName(seedName)
                                    }
                                }
                            ) {
                                Icon(Icons.Default.Search, contentDescription = null)
                                Spacer(modifier = Modifier.width(4.dp))
                                Text("查ID")
                            }
                        }
                    }
                    
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        OutlinedTextField(
                            value = seedId,
                            onValueChange = { seedId = it },
                            label = { Text("节点ID") },
                            modifier = Modifier.weight(1f),
                            singleLine = true
                        )
                        
                        var depthExpanded by remember { mutableStateOf(false) }
                        ExposedDropdownMenuBox(
                            expanded = depthExpanded,
                            onExpandedChange = { depthExpanded = !depthExpanded }
                        ) {
                            OutlinedTextField(
                                value = "${depth} 跳",
                                onValueChange = {},
                                readOnly = true,
                                label = { Text("深度") },
                                trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = depthExpanded) },
                                modifier = Modifier.menuAnchor().weight(1f)
                            )
                            ExposedDropdownMenu(
                                expanded = depthExpanded,
                                onDismissRequest = { depthExpanded = false }
                            ) {
                                listOf(1, 2, 3).forEach { d ->
                                    DropdownMenuItem(
                                        text = { Text("$d 跳") },
                                        onClick = {
                                            depth = d
                                            depthExpanded = false
                                        }
                                    )
                                }
                            }
                        }
                        
                        Button(
                            onClick = {
                                val id = seedId.toLongOrNull()
                                if (id != null) {
                                    graphViewModel.loadGraph(seedType, id, depth)
                                }
                            },
                            enabled = seedId.toLongOrNull() != null
                        ) {
                            Text("加载")
                        }
                    }
                }
            }
            
            // 图谱信息
            if (nodes.isNotEmpty() || edges.isNotEmpty()) {
                Card(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 16.dp)
                ) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(16.dp),
                        horizontalArrangement = Arrangement.spacedBy(16.dp)
                    ) {
                        Text(
                            text = "节点：${nodes.size}",
                            style = MaterialTheme.typography.bodyMedium
                        )
                        Text(
                            text = "边：${edges.size}",
                            style = MaterialTheme.typography.bodyMedium
                        )
                    }
                }
            }
            
            // 图谱内容（简化版：列表显示）
            when (uiState) {
                is com.exobrain.app.ui.viewmodel.GraphUiState.Loading -> {
                    LoadingState(
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.GraphUiState.Error -> {
                    ErrorState(
                        message = (uiState as com.exobrain.app.ui.viewmodel.GraphUiState.Error).message,
                        onRetry = {
                            val id = seedId.toLongOrNull()
                            if (id != null) {
                                graphViewModel.loadGraph(seedType, id, depth)
                            }
                        },
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f)
                    )
                }
                is com.exobrain.app.ui.viewmodel.GraphUiState.PersonFound -> {
                    val personFound = uiState as com.exobrain.app.ui.viewmodel.GraphUiState.PersonFound
                    LaunchedEffect(personFound.person.id) {
                        seedId = personFound.person.id.toString()
                        graphViewModel.loadGraph("person", personFound.person.id, depth)
                    }
                }
                is com.exobrain.app.ui.viewmodel.GraphUiState.Success -> {
                    if (nodes.isEmpty() && edges.isEmpty()) {
                        EmptyState(
                            message = "暂无数据",
                            modifier = Modifier
                                .fillMaxSize()
                                .weight(1f)
                        )
                    } else {
                        LazyColumn(
                            modifier = Modifier
                                .fillMaxSize()
                                .weight(1f),
                            contentPadding = PaddingValues(16.dp),
                            verticalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            item {
                                Text(
                                    text = "节点列表",
                                    style = MaterialTheme.typography.titleMedium
                                )
                            }
                            items(nodes, key = { it.id }) { node ->
                                GraphNodeItem(
                                    node = node,
                                    onClick = {
                                        graphViewModel.selectNode(node)
                                        node.rawId?.let { rawId ->
                                            onNodeClick(node.type, rawId)
                                        }
                                    }
                                )
                            }
                            
                            if (edges.isNotEmpty()) {
                                item {
                                    Spacer(modifier = Modifier.height(16.dp))
                                    Text(
                                        text = "关系列表",
                                        style = MaterialTheme.typography.titleMedium
                                    )
                                }
                                items(edges, key = { "${it.from}->${it.to}" }) { edge ->
                                    GraphEdgeItem(edge = edge)
                                }
                            }
                        }
                    }
                }
                else -> {
                    EmptyState(
                        message = "选择节点类型和ID，然后点击加载",
                        modifier = Modifier
                            .fillMaxSize()
                            .weight(1f)
                    )
                }
            }
            
            // 节点信息对话框
            selectedNode?.let { node ->
                AlertDialog(
                    onDismissRequest = { graphViewModel.selectNode(null) },
                    title = { Text("节点信息") },
                    text = {
                        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text("类型：${node.type}")
                            Text("ID：${node.rawId}")
                            node.label?.let { Text("标签：$it") }
                        }
                    },
                    confirmButton = {
                        TextButton(onClick = { graphViewModel.selectNode(null) }) {
                            Text("关闭")
                        }
                    }
                )
            }
        }
    }
}

@Composable
fun GraphNodeItem(
    node: GraphNode,
    onClick: () -> Unit
) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = node.label ?: "${node.type} #${node.rawId}",
                    style = MaterialTheme.typography.bodyMedium
                )
                Text(
                    text = "类型：${getNodeTypeLabel(node.type)} | ID：${node.rawId}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            Surface(
                shape = MaterialTheme.shapes.small,
                color = getNodeTypeColor(node.type)
            ) {
                Text(
                    text = getNodeTypeLabel(node.type),
                    modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp),
                    style = MaterialTheme.typography.labelSmall
                )
            }
        }
    }
}

@Composable
fun GraphEdgeItem(edge: GraphEdge) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(12.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Text(
                    text = "${edge.from} → ${edge.to}",
                    style = MaterialTheme.typography.bodyMedium
                )
                Text(
                    text = edge.label,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            Text(
                text = "w: ${edge.weight}",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
    }
}

private fun getNodeTypeLabel(type: String): String {
    return when (type) {
        "person" -> "人物"
        "note" -> "笔记"
        "reminder" -> "提醒"
        else -> type
    }
}

@Composable
private fun getNodeTypeColor(type: String): androidx.compose.ui.graphics.Color {
    return when (type) {
        "person" -> MaterialTheme.colorScheme.primaryContainer
        "note" -> MaterialTheme.colorScheme.secondaryContainer
        "reminder" -> MaterialTheme.colorScheme.tertiaryContainer
        else -> MaterialTheme.colorScheme.surfaceVariant
    }
}

