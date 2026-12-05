buildscript {
    dependencies {
        classpath("org.jetbrains.kotlin:kotlin-gradle-plugin:2.5.0")
    }
}

plugins {
    id("com.android.application") version "9.5.3" apply false
    id("org.jetbrains.kotlin.plugin.compose") version "2.5.0" apply false
    id("org.jetbrains.kotlin.plugin.serialization") version "2.5.0" apply false
}

// The build output stays out of the working tree: a tree that iCloud synchronizes loses and duplicates files under a running build.
val output = File(System.getenv("LINAGER_ANDROID_BUILD") ?: (System.getProperty("user.home") + "/.cache/linager-android"))
allprojects {
    layout.buildDirectory.set(File(output, project.name))
}
