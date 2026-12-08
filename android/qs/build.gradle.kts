plugins {
    id("com.android.application")
}

// the version of the release being prepared; the build script of a release gives its own
val version = System.getenv("LINAGER_VERSION")?.removePrefix("v") ?: "1.18.0"
val code = version.substringBefore('-').split('.').map { it.toInt() }.let { (major, minor, patch) -> major * 10000 + minor * 100 + patch }
val output = System.getenv("LINAGER_ANDROID_BUILD") ?: (System.getProperty("user.home") + "/.cache/linager-android")

// Quick Support: the application a person installs to be helped once. Its core is the Go program of the Windows one
// (qs/core.sh builds it into the native libraries), the windows here are plain Android views and need no library. What only
// one variant has lies in src/full and src/view.
android {
    namespace = "app.linager.qs"
    compileSdk {
        version = release(37) { minorApiLevel = 2 }
    }

    defaultConfig {
        applicationId = "app.linager.qs"
        // Android 13: the keys are typed through the accessibility service, which can do it since then
        minSdk = 33
        targetSdk = 37
        versionCode = code
        versionName = version
        ndk { abiFilters += listOf("arm64-v8a", "armeabi-v7a") }
    }

    // Two variants of one application: with the control of the phone (an accessibility service, which a phone may refuse to a
    // package from the internet), and the screen only, where the helper points at what to tap.
    flavorDimensions += "mode"
    productFlavors {
        create("full") { dimension = "mode" }
        create("view") { dimension = "mode" }
    }

    sourceSets {
        getByName("main") {
            // the font, the icon of the application and the window colour are the ones of the client
            res.directories.add("../app/src/main/res")
            jniLibs.directories.add("$output/qs-core")
        }
    }

    // the core is a program that is started, so it has to lie as a file on the phone
    packaging { jniLibs { useLegacyPackaging = true } }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
            // replaced by the key of the project after the build (packaging/android-sign.sh)
            signingConfig = signingConfigs.getByName("debug")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    testImplementation("junit:junit:4.13.2")
}
