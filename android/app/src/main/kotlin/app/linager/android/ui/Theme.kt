package app.linager.android.ui

import androidx.compose.animation.core.spring
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.text.TextAutoSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.sp
import app.linager.android.R

/** The palette of ios/App/UI/Theme.swift: milk in the light theme, graphite in the dark one. A change there is a change here. */
class Palette(val dark: Boolean) {
    private fun dyn(light: Long, night: Long, la: Float = 1f, da: Float = 1f): Color =
        Color(0xFF000000 or if (dark) night else light).copy(alpha = if (dark) da else la)

    val bg = dyn(0xF9F8F5, 0x1E2024)
    val menu = dyn(0xE8E6DF, 0x141517)
    val fg = dyn(0x24231F, 0xECEBE8)
    val fg2 = dyn(0x5B5951, 0xB2B2AF)
    val mute = dyn(0x97948A, 0x7C7F86)
    val line = dyn(0xE6E3DA, 0x2B2D32)
    val chip = dyn(0xEEECE5, 0x2A2C31)
    val chipFg = dyn(0x6A675E, 0xA3A5AB)
    val hover = dyn(0x24231F, 0xFFFFFF, 0.06f, 0.06f)
    val accent = dyn(0x2F6FED, 0x6F9CFF)
    val accentT = dyn(0x1D4FD8, 0x6FA8FF)
    val accentSoft = dyn(0x2F6FED, 0x6F9CFF, 0.11f, 0.16f)
    val onAccent = dyn(0xFFFFFF, 0x0E1730)
    val ok = dyn(0x139A64, 0x34C98B)
    val okT = dyn(0x0E7A4F, 0x5BD9A3)
    val okS = dyn(0x139A64, 0x34C98B, 0.10f, 0.12f)
    val warn = dyn(0xC9800A, 0xF0A93B)
    val warnT = dyn(0x8F5600, 0xF4BC63)
    val warnS = dyn(0xC9800A, 0xF0A93B, 0.12f, 0.13f)
    val crit = dyn(0xD93F3D, 0xF2615F)
    val critT = dyn(0xB42B29, 0xF78785)
    val critS = dyn(0xD93F3D, 0xF2615F, 0.10f, 0.13f)
    val bar = dyn(0xBAB6AA, 0x5C5F66)
    val track = dyn(0xEAE7DE, 0x2A2C31)
    val off = dyn(0xB3B9C4, 0x4D535E)
    val shadow = dyn(0x1E1C14, 0x000000, 0.26f, 0.65f)
    val tile = dyn(0xEFEEEB, 0x282A2E)
    val term = dyn(0xF2F1EC, 0x141619)
    /** A record that is picked: the accent over the page. */
    val sel = dyn(0xE2E9F9, 0x2D3C58)
    val pop = dyn(0xFFFFFF, 0x30343C)
    // the extra keyboard: the colour of the keyboard of the iPhone, a block of keys on it, a key that is pressed
    val keyboard = dyn(0xD1D3D7, 0x2B2B2E)
    val keyBlock = dyn(0xFFFFFF, 0xFFFFFF, 0.55f, 0.10f)
    val keyPress = dyn(0xFFFFFF, 0x5A5A5E)
}

val LocalPalette = staticCompositionLocalOf { Palette(false) }

/** The scope of the activity: what a screen starts and must outlive it (a terminal). */
val LocalAppScope = staticCompositionLocalOf<kotlinx.coroutines.CoroutineScope> { error("no scope") }

val theme: Palette
    @Composable get() = LocalPalette.current

val Ubuntu = FontFamily(
    Font(R.font.ubuntu_regular, FontWeight.Normal),
    Font(R.font.ubuntu_medium, FontWeight.Medium),
    Font(R.font.ubuntu_bold, FontWeight.Bold),
)
val UbuntuMono = FontFamily(Font(R.font.ubuntu_mono_regular, FontWeight.Normal), Font(R.font.ubuntu_mono_bold, FontWeight.Bold))

// the springs of the iPhone application: stiffness is (2π / response)², damping the fraction
fun <T> drawerSpring() = spring<T>(dampingRatio = 0.86f, stiffness = 224f)
fun <T> snapSpring() = spring<T>(dampingRatio = 0.82f, stiffness = 341f)

/** A line of text in Ubuntu: `size` is in the points of the mockup. */
@Composable
fun Txt(
    text: String,
    size: Float,
    color: Color,
    modifier: Modifier = Modifier,
    weight: FontWeight = FontWeight.Normal,
    mono: Boolean = false,
    lines: Int = Int.MAX_VALUE,
    tracking: Float = 0f,
    align: TextAlign = TextAlign.Unspecified,
    // the letters get smaller, down to this part of the size, before a word is cut
    shrink: Float = 1f,
) {
    BasicText(
        text,
        modifier,
        autoSize = if (shrink < 1f) TextAutoSize.StepBased((size * shrink).sp, size.sp, 0.5.sp) else null,
        style = TextStyle(
            color = color,
            fontSize = size.sp,
            fontWeight = weight,
            fontFamily = if (mono) UbuntuMono else Ubuntu,
            letterSpacing = tracking.sp,
            textAlign = align,
            fontFeatureSettings = if (mono) null else "tnum",
        ),
        maxLines = lines,
        overflow = TextOverflow.Ellipsis,
        softWrap = lines != 1,
    )
}
