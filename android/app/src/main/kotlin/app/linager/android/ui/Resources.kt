package app.linager.android.ui

import android.content.Context
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import org.json.JSONObject

private fun Context.asset(name: String) = JSONObject(assets.open(name).bufferedReader().use { it.readText() })

/** The words of the application: the catalog of the iPhone application (assets/strings.json, made by android/tools/gen.py). */
object Strings {
    private lateinit var all: JSONObject

    /** "ru" or "en"; what reads it is drawn again when it changes. */
    var language by mutableStateOf("ru")

    val ru get() = language == "ru"

    fun load(context: Context) {
        if (!::all.isInitialized) all = context.asset("strings.json")
    }

    fun get(key: String, vararg args: Any): String {
        val entry = all.optJSONObject(key) ?: return key
        val text = entry.optString(language).ifEmpty { entry.optString("en", key) }
        return if (args.isEmpty()) text else String.format(text, *args)
    }
}

fun L(key: String, vararg args: Any): String = Strings.get(key, *args)

private class Shape(val path: Path, val fill: Boolean)

/** The glyphs of the iPhone application (assets/icons.json): a 24 point grid, round strokes. */
object Icons {
    private var stroke = 1.8f
    private val all = HashMap<String, List<Any>>()
    private lateinit var data: JSONObject
    private val parsed = HashMap<String, List<Pair<Path, Boolean>>>()

    fun load(context: Context) {
        if (::data.isInitialized) return
        val file = context.asset("icons.json")
        stroke = file.getDouble("stroke").toFloat()
        data = file.getJSONObject("icons")
    }

    fun has(name: String) = data.has(name)

    private fun shapes(name: String): List<Pair<Path, Boolean>> = parsed.getOrPut(name) {
        val list = data.optJSONArray(name) ?: return@getOrPut emptyList()
        (0 until list.length()).map { i ->
            val shape = list.getJSONObject(i)
            PathParser().parsePathString(shape.getString("d")).toPath() to shape.getBoolean("fill")
        }
    }

    @Composable
    fun Draw(name: String, size: Dp, color: Color, modifier: Modifier = Modifier) {
        val shapes = shapes(name)
        Canvas(modifier.size(size)) {
            val k = this.size.minDimension / 24f
            val line = Stroke(width = stroke, cap = StrokeCap.Round, join = StrokeJoin.Round)
            scale(k, k, pivot = androidx.compose.ui.geometry.Offset.Zero) {
                for ((path, fill) in shapes) {
                    if (fill) drawPath(path, color)
                    drawPath(path, color, style = line)
                }
            }
        }
    }
}

@Composable
fun Icon(name: String, size: Int = 22, color: Color = theme.fg2, modifier: Modifier = Modifier) {
    Icons.Draw(name, size.dp, color, modifier)
}
