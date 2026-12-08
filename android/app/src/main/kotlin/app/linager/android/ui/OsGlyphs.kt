package app.linager.android.ui

import android.content.Context
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import org.json.JSONObject

/**
 * The marks of the operating systems (assets/os.json, from docs/design/icons/gen_os.py), and whether the person wants to see them.
 */
object OsGlyphs {
    /** The switch of the settings ("Внешний вид"); the state of the shell keeps it between starts. */
    var shown by mutableStateOf(true)

    private class Shape(val path: Path, val fill: String, val stroke: String?, val width: Float)

    private var data: JSONObject? = null
    private val parsed = HashMap<String, List<Shape>>()

    fun load(context: Context) {
        if (data == null) data = context.assets.open("os.json").bufferedReader().use { JSONObject(it.readText()) }
    }

    private fun shapes(name: String): List<Shape> = parsed.getOrPut(name) {
        val list = data?.getJSONObject("icons")?.optJSONArray(name) ?: return emptyList()
        (0 until list.length()).map { i ->
            val s = list.getJSONObject(i)
            Shape(PathParser().parsePathString(s.getString("d")).toPath(), s.getString("fill"), s.optString("stroke").ifEmpty { null }, s.optDouble("width", 0.0).toFloat())
        }
    }

    private fun color(name: String, dark: Boolean): Color {
        val hex = if (name.startsWith("#")) name else data!!.getJSONObject("colors").getJSONObject(if (dark) "dark" else "light").getString(name)
        return Color(android.graphics.Color.parseColor(hex))
    }

    /** "windows", "mac", "linux" or "android". */
    @Composable
    fun Draw(name: String, label: String, dark: Boolean) {
        val shapes = shapes(name)
        Canvas(Modifier.size(18.dp).semantics { contentDescription = label }) {
            val k = size.minDimension / 24f
            scale(k, k, pivot = Offset.Zero) {
                for (s in shapes) {
                    drawPath(s.path, color(s.fill, dark))
                    if (s.stroke != null) drawPath(s.path, color(s.stroke, dark), style = Stroke(width = s.width))
                }
            }
        }
    }
}

@Composable
fun SystemMark(windows: Boolean, mac: Boolean, android: Boolean = false) {
    if (!OsGlyphs.shown) return
    OsGlyphs.Draw(
        if (android) "android" else if (windows) "windows" else if (mac) "mac" else "linux",
        if (android) "Android" else if (windows) "Windows" else if (mac) "macOS" else "Linux", theme.dark,
    )
}
