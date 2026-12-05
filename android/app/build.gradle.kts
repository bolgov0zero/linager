plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.plugin.compose")
    id("org.jetbrains.kotlin.plugin.serialization")
}

// the version of the release being prepared; the build script of a release gives its own
val version = System.getenv("LINAGER_VERSION")?.removePrefix("v") ?: "1.14.0"
// Android takes a newer package only with a number that is not smaller: 1.14.0 is 11400
val code = version.substringBefore('-').split('.').map { it.toInt() }.let { (major, minor, patch) -> major * 10000 + minor * 100 + patch }

android {
    namespace = "app.linager.android"
    compileSdk {
        version = release(37) { minorApiLevel = 2 }
    }

    defaultConfig {
        applicationId = "app.linager.android"
        minSdk = 26
        targetSdk = 37
        versionCode = code
        versionName = version
        // the phones: the terminal library brings native code for four architectures
        ndk { abiFilters += listOf("arm64-v8a", "armeabi-v7a") }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            // Android installs signed packages only. There is no key of our own yet: the key of the Android tools of this machine signs the
            // package, which is enough for a test phone.
            signingConfig = signingConfigs.getByName("debug")
        }
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    val bom = platform("androidx.compose:compose-bom:2026.12.00")
    implementation(bom)
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.foundation:foundation")
    implementation("androidx.activity:activity-compose:1.13.0")
    // the HTTP client: a pinned certificate, the stream of live events, later the WebSocket of the terminal
    implementation("com.squareup.okhttp3:okhttp:5.5.1")
    // the emulator of the terminal (Apache-2.0, libvterm inside: MIT); the version is pinned, it reads what a server prints
    implementation("org.connectbot:termlib:0.4.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.13.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.11.0")
    testImplementation("junit:junit:4.13.2")
    testImplementation("org.jetbrains.kotlinx:kotlinx-coroutines-test:1.11.0")
}

// the tests of the client run against the stand-in server of the iOS tests, which lies outside of this build
tasks.withType<Test>().configureEach {
    inputs.dir(rootProject.file("../ios/Tests/LinagerKitTests/Fixtures")).withPathSensitivity(PathSensitivity.RELATIVE)
}
