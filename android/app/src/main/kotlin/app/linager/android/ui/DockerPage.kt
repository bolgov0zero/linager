package app.linager.android.ui

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import java.time.Instant

// Containers and images (ios/App/Server/DockerSection.swift).

private sealed interface DockerSheet {
    data class Container(val id: String) : DockerSheet
    data class Image(val id: String) : DockerSheet
    data object Pull : DockerSheet
    data class Job(val job: StreamJob) : DockerSheet
}

private const val IMAGE = "img:"

@Composable
fun DockerPage(ui: ServerUi) {
    val context = LocalContext.current
    val load = loading(5) { ui.get<DockerInfo>("docker") }
    var sheet by remember { mutableStateOf<DockerSheet?>(null) }
    var checking by remember { mutableStateOf(false) }
    var checkedAt by remember { mutableStateOf<Long?>(null) }
    val containers = load.data?.containers.orEmpty()
    val images = load.data?.images.orEmpty()
    val updatable = containers.filter { it.hasNewImage }
    val unused = images.filter { !it.used }
    ui.selection.keep(containers.map { it.id } + images.map { IMAGE + it.id })

    fun act(c: DockerContainer, action: String) = ui.run {
        try {
            ui.act("POST", "docker/containers/${pathPart(c.id)}/$action", json(ConfirmFlag(action == "remove")), 180)
            ui.say(L("srv.dock.done", c.name))
        } finally {
            load.reload()
        }
    }
    fun ignore(c: DockerContainer) = ui.run {
        ui.act("PUT", "docker-ignore", json(DockerIgnore(c.name, !c.ignored)))
        ui.say(L("srv.dock.done", c.name))
        load.reload()
    }
    fun check() {
        if (checking) return
        checking = true
        ui.run(failed = { checking = false; ui.say(errorText(it)) }) {
            val result = ui.send<DockerCheck>("POST", "docker/check", "{}", 300)
            checking = false
            checkedAt = Instant.now().epochSecond
            ui.say(L("srv.dock.checked", result.new))
            load.reload()
        }
    }
    fun showLogs(c: DockerContainer) {
        sheet = DockerSheet.Job(StreamJob(L("srv.dock.logs.title", c.name), ServerStream.DockerLogs(c.id), isLog = true))
    }
    fun askUpdate(c: DockerContainer) = ui.popups.ask(L("srv.dock.update.ask", c.name), L("srv.dock.update.text"), L("srv.dock.update.go"), destructive = false) {
        sheet = DockerSheet.Job(StreamJob(L("srv.dock.update.title", c.name), ServerStream.DockerUpdate(listOf(c.id))))
    }
    fun askRemove(c: DockerContainer) = ui.popups.ask(L("srv.dock.confirmRemove", c.name), L("srv.dock.removeText"), L("srv.dock.remove")) { act(c, "remove") }
    suspend fun remove(image: DockerImage) = ui.act("DELETE", "docker/images/${pathPart(image.id)}")
    fun askRemove(image: DockerImage) = ui.popups.ask(L("srv.dock.removeImage.ask"), L("srv.dock.removeImage.text", image.title, sizeText(image.size)), L("srv.dock.remove")) {
        ui.run {
            try {
                remove(image)
                ui.say(L("srv.dock.removedImage"))
            } finally {
                load.reload()
            }
        }
    }
    fun prune() {
        if (unused.isEmpty()) return
        val list = unused
        ui.selection.end()
        ui.popups.ask(L("srv.dock.prune.ask"), L("srv.dock.prune.text", list.size, sizeText(list.sumOf { it.size })), L("srv.dock.remove")) {
            ui.run {
                var failed = 0
                for (image in list) {
                    try {
                        remove(image)
                    } catch (e: LinagerError) {
                        failed++
                    }
                }
                ui.say(if (failed == 0) L("srv.dock.prune.done", list.size) else L("srv.dock.prune.partly", list.size - failed, failed))
                load.reload()
            }
        }
    }

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) {
            val info = load.data!!
            if (!info.available) {
                EmptyNote("box", L("srv.dock.none"))
                return@SectionScroll
            }
            val n = updatable.size
            val checked = containers.any { it.upd.isNotEmpty() }
            InfoCard(
                if (n > 0) "download" else "box",
                if (n > 0) L("srv.dock.upd.title", n) else L(if (checked) "srv.dock.upd.none" else "srv.dock.upd.unknown"),
                checkedAt?.let { L("srv.dock.upd.checkedAt", clock(it, "HH:mm")) } ?: L("srv.dock.upd.count", containers.size),
            ) {
                if (n > 0) {
                    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) { updatable.forEach { CardLine("box", "${it.name} · ${it.image}") } }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    PageButton(if (n > 0) "" else L("srv.dock.check"), "rotate", busy = checking, fixed = n > 0) { check() }
                    if (n > 0) {
                        PageButton(L("srv.dock.upd.all"), primary = true) {
                            ui.selection.end()
                            ui.popups.ask(L("srv.dock.updateAll.ask", n), L("srv.dock.updateAll.text", updatable.joinToString(", ") { it.name }), L("srv.dock.upd.all"), destructive = false) {
                                sheet = DockerSheet.Job(StreamJob(L("srv.dock.updateAll.title"), ServerStream.DockerUpdate(updatable.map { it.id })))
                            }
                        }
                    }
                }
            }
            BlockTitle(L("srv.dock.containers"))
            if (containers.isEmpty()) Txt(L("srv.dock.noContainers"), 14.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
            containers.forEach { c ->
                key(c.id) {
                    SwipeRow(c.id, ui.selection) {
                        val detail = buildList {
                            add(c.status)
                            if (c.isRunning) {
                                add(String.format(java.util.Locale.US, "CPU %.1f%%", c.cpu))
                                if (c.memUsed > 0) add(sizeText(c.memUsed))
                            }
                        }.filter { it.isNotEmpty() }.joinToString(" · ")
                        ManageRecord(c.name, c.image, detail, onClick = { sheet = DockerSheet.Container(c.id) }, lead = { StateDot(if (c.isRunning) theme.ok else theme.off) }) {
                            if (c.hasNewImage) TextBadge(L("srv.dock.newImage"), BadgeTone.WARN)
                        }
                    }
                }
            }
            if (images.isNotEmpty()) {
                BlockTitle(L("srv.dock.images"), if (unused.isEmpty()) null else L("srv.dock.prune")) { prune() }
                images.forEach { image ->
                    key(image.id) {
                        SwipeRow(IMAGE + image.id, ui.selection, swipes = !image.used) {
                            ManageRecord(image.title, L(if (image.used) "srv.dock.used" else "srv.dock.unused"), mono = true, onClick = { sheet = DockerSheet.Image(image.id) }, lead = { RecordSign("layers") }) {
                                Txt(sizeText(image.size), 14f, theme.mute, lines = 1)
                            }
                        }
                    }
                }
            }
            TopActions {
                PageButton(L("srv.dock.pull"), "download") {
                    ui.selection.end()
                    sheet = DockerSheet.Pull
                }
            }
        }

        val id = ui.selection.ids.firstOrNull().orEmpty()
        fun picked(run: (DockerContainer) -> Unit): (List<String>) -> Unit = {
            val c = containers.firstOrNull { it.id == id }
            ui.selection.end()
            if (c != null) run(c)
        }
        fun copy(text: String) {
            copyText(context, text)
            ui.selection.end()
            ui.say(L("common.copied"))
        }
        if (id.startsWith(IMAGE)) {
            val image = images.firstOrNull { IMAGE + it.id == id }
            ActionPanel(
                ui.selection, ui.popups,
                listOf(
                    PanelAction("trash", L("srv.dock.removeImage"), true) { ui.selection.end(); image?.let { askRemove(it) } },
                    PanelAction("copy", L("ctx.copyName")) { copy(image?.title.orEmpty()) },
                ),
                lift = dockLift(ui),
            )
        } else {
            val c = containers.firstOrNull { it.id == id }
            val running = c?.isRunning == true
            ActionPanel(
                ui.selection, ui.popups,
                listOf(
                    PanelAction("update", L("srv.dock.update"), run = picked { askUpdate(it) }),
                    PanelAction("rotate", L("srv.svc.act.restart"), run = picked { act(it, "restart") }),
                    PanelAction(if (running) "square" else "play", L(if (running) "srv.svc.act.stop" else "srv.svc.act.start"), run = picked { act(it, if (running) "stop" else "start") }),
                    PanelAction("lines", L("srv.dock.logs"), run = picked { showLogs(it) }),
                    PanelAction("trash", L("srv.dock.removeContainer"), true, run = picked { askRemove(it) }),
                ),
                listOf(
                    PanelAction("eye", L(if (c?.ignored == true) "srv.dock.unignore" else "srv.dock.ignore"), run = picked { ignore(it) }),
                    PanelAction("copy", L("ctx.copyName")) { copy(c?.name.orEmpty()) },
                ),
                lift = dockLift(ui),
            )
        }
    }

    val close = { sheet = null }
    when (val open = sheet) {
        null -> {}
        is DockerSheet.Container -> {
            val c = containers.firstOrNull { it.id == open.id }
            if (c != null) SheetFrame(c.name, close, c.status, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
                SheetFact(L("srv.dock.f.state"), L(if (c.isRunning) "srv.dock.running" else "srv.dock.stopped"), badge = if (c.isRunning) BadgeTone.OK else BadgeTone.MUTE)
                SheetFact(L("srv.dock.f.image"), c.image, mono = true)
                if (c.ports.isNotEmpty()) SheetFact(L("srv.dock.f.ports"), c.ports.joinToString(", "), mono = true)
                if (c.project.isNotEmpty()) SheetFact(L("srv.dock.f.project"), c.project)
                if (c.isRunning) {
                    SheetFact(L("srv.dock.f.cpu"), String.format(java.util.Locale.US, "%.1f%%", c.cpu))
                    if (c.memUsed > 0) SheetFact(L("srv.dock.f.mem"), sizeText(c.memUsed))
                }
                if (c.hasNewImage) NoteBlock(L("srv.dock.newImageNote"), NoteTone.WARN, "download")
                ActionRow("update", L("srv.dock.update"), L("srv.dock.update.sub")) { close(); askUpdate(c) }
                ActionRow("rotate", L("srv.svc.act.restart")) { close(); act(c, "restart") }
                ActionRow(if (c.isRunning) "square" else "play", L(if (c.isRunning) "srv.svc.act.stop" else "srv.svc.act.start")) { close(); act(c, if (c.isRunning) "stop" else "start") }
                ActionRow("lines", L("srv.dock.logs")) { showLogs(c) }
                ActionRow("eye", L(if (c.ignored) "srv.dock.unignore" else "srv.dock.ignore")) { close(); ignore(c) }
                ActionRow("trash", L("srv.dock.removeContainer"), L("srv.dock.removeContainer.sub"), danger = true) { close(); askRemove(c) }
            }
        }
        is DockerSheet.Image -> {
            val image = images.firstOrNull { it.id == open.id }
            if (image != null) SheetFrame(image.title, close, footer = { ShortButton(L("common.close"), onClick = close) }) {
                SheetFact(L("srv.dock.f.size"), sizeText(image.size))
                SheetFact(L("srv.dock.f.used"), L(if (image.used) "common.yes" else "common.no"))
                if (image.repoTags.size > 1) SheetFact(L("srv.dock.f.tags"), image.repoTags.joinToString("\n"), mono = true)
                if (image.used) NoteBlock(L("srv.dock.image.usedNote"))
                else ActionRow("trash", L("srv.dock.removeImage"), L("srv.dock.removeImage.sub"), danger = true) { close(); askRemove(image) }
            }
        }
        DockerSheet.Pull -> {
            var name by remember { mutableStateOf("") }
            val image = name.trim()
            val valid = ServerStream.DockerPull(image).query() != null
            SheetFrame(L("srv.dock.pull"), close, footer = {
                ShortButton(L("common.cancel"), onClick = close)
                ShortButton(L("srv.dock.pull.do"), primary = true, enabled = valid) { sheet = DockerSheet.Job(StreamJob(L("srv.dock.pull.title", image), ServerStream.DockerPull(image))) }
            }) {
                Field(L("srv.dock.pull.label"), name, { name = it }, prompt = "nginx:1.27", mono = true)
                InlineError(if (image.isEmpty() || valid) null else L("srv.dock.pull.bad"))
            }
        }
        is DockerSheet.Job -> StreamSheet(ui, open.job, close) { ui.run { load.reload() } }
    }
}
