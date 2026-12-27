import java.io.File

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.plugin.compose")
}

val caolisVersion = rootProject.file("../../version.txt").readText().trim()
require(Regex("(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)").matches(caolisVersion))
val caolisParts = caolisVersion.split('.').map(String::toInt)
require(caolisParts[0] <= 2099 && caolisParts[1] <= 999 && caolisParts[2] <= 999)
val caolisVersionCode = caolisParts[0] * 1_000_000 + caolisParts[1] * 1_000 + caolisParts[2] + 1
val releaseStore = providers.environmentVariable("CAOLIS_KEYSTORE_PATH").orNull

android {
    namespace = "com.caolis.android"
    compileSdk {
        version = release(37) {
            minorApiLevel = 2
        }
    }

    defaultConfig {
        applicationId = "com.caolis.android"
        minSdk = 26
        targetSdk = 36
        versionCode = caolisVersionCode
        versionName = caolisVersion
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }

    signingConfigs {
        if (releaseStore != null) {
            create("distribution") {
                storeFile = file(releaseStore)
                storePassword = providers.environmentVariable("CAOLIS_KEYSTORE_PASSWORD").get()
                keyAlias = providers.environmentVariable("CAOLIS_KEY_ALIAS").get()
                keyPassword = providers.environmentVariable("CAOLIS_KEY_PASSWORD").get()
            }
        }
    }
    buildTypes {
        release {
            if (releaseStore != null) {
                signingConfig = signingConfigs.getByName("distribution")
            } else if (providers.gradleProperty("caolisTemporarySigning").orNull == "true") {
                signingConfig = signingConfigs.getByName("debug")
            }
        }
    }

    buildFeatures { compose = true }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlin {
        compilerOptions {
            jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
        }
    }
}

dependencies {
    implementation(files("libs/caolis-core.aar"))

    val composeBom = platform("androidx.compose:compose-bom:2026.12.00")
    implementation(composeBom)
    androidTestImplementation(composeBom)

    implementation("androidx.activity:activity-compose:1.13.0")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.11.1")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-core")
    implementation("androidx.compose.ui:ui-tooling-preview")
    debugImplementation("androidx.compose.ui:ui-tooling")

    implementation("androidx.media3:media3-exoplayer:1.11.1")
    implementation("androidx.media3:media3-session:1.11.1")
    implementation("androidx.documentfile:documentfile:1.1.0")
    implementation("io.coil-kt:coil-compose:2.7.0")
    implementation("com.journeyapps:zxing-android-embedded:4.3.0")
    implementation("com.google.zxing:core:3.5.4")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.10.2")

    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20240303")
    androidTestImplementation("androidx.test.ext:junit:1.3.0")
    androidTestImplementation("androidx.test.espresso:espresso-core:3.7.0")
    androidTestImplementation("androidx.compose.ui:ui-test-junit4")
    debugImplementation("androidx.compose.ui:ui-test-manifest")
}

// Include AGP's compiled Kotlin tests in the test worker classpath.
tasks.withType<org.gradle.api.tasks.testing.Test>().configureEach {
    if (name.startsWith("test") && name.endsWith("UnitTest")) {
        val variant = name.removePrefix("test").removeSuffix("UnitTest")
        val compiler = "compile${variant}UnitTestKotlin"
        classpath += files(provider { tasks.named(compiler).get().outputs.files })
    }
}

// Gradle's Windows test worker can lose classpath entries containing Cyrillic
// characters. Stage the project classes in an ASCII-path JAR in that case.
val testStage = File(
    System.getProperty("java.io.tmpdir"),
    "caolis-tests-${projectDir.absolutePath.hashCode().toUInt().toString(16)}",
)
if (System.getProperty("os.name").startsWith("Windows", ignoreCase = true) &&
    projectDir.absolutePath.any { it.code > 127 } &&
    testStage.absolutePath.all { it.code <= 127 }
) {
    androidComponents.onVariants { variant ->
        val component = variant.name
        val name = component.replaceFirstChar { it.uppercaseChar() }
        val build = layout.buildDirectory
        val stagedClasses = tasks.register<org.gradle.api.tasks.bundling.Jar>("stage${name}UnitTestClasses") {
            dependsOn("compile${name}UnitTestKotlin", "compile${name}UnitTestJavaWithJavac", "bundle${name}ClassesToRuntimeJar")
            from(build.dir("intermediates/built_in_kotlinc/${component}UnitTest/compile${name}UnitTestKotlin/classes"))
            from(build.dir("intermediates/javac/${component}UnitTest/compile${name}UnitTestJavaWithJavac/classes"))
            from(zipTree(build.file("intermediates/runtime_app_classes_jar/${component}/bundle${name}ClassesToRuntimeJar/classes.jar")))
            duplicatesStrategy = org.gradle.api.file.DuplicatesStrategy.EXCLUDE
            destinationDirectory.set(testStage)
            archiveFileName.set("${component}-classes.jar")
        }
        gradle.projectsEvaluated {
            tasks.withType<org.gradle.api.tasks.testing.Test>().configureEach {
                if (this.name == "test${name}UnitTest") {
                    dependsOn(stagedClasses)
                    classpath += files(stagedClasses.flatMap { it.archiveFile })
                }
            }
        }
    }
}


