# The Android app around the Go core. Build both with make android; see
# docs/PLAN_MOVIL.md.
cmake_minimum_required(VERSION 3.21)
project(prodpanel-mobile LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Qt6 6.6 REQUIRED COMPONENTS Quick)
qt_standard_project_setup(REQUIRES 6.6)
qt_policy(SET QTP0004 NEW)

# The Go core, built by make android-core for this ABI.
set(PRODCORE ${CMAKE_CURRENT_SOURCE_DIR}/../../build/android/${CMAKE_ANDROID_ARCH_ABI}/libprodcore.so)
if(NOT EXISTS ${PRODCORE})
    message(FATAL_ERROR "Falta ${PRODCORE}: ejecuta make android-core")
endif()
add_library(prodcore SHARED IMPORTED)
set_target_properties(prodcore PROPERTIES IMPORTED_LOCATION ${PRODCORE})

qt_add_executable(prodpanel-mobile main.cpp corebackend.h corebackend.cpp)
qt_add_qml_module(prodpanel-mobile URI ProdPanelMobile QML_FILES qml/Probe.qml)
target_link_libraries(prodpanel-mobile PRIVATE Qt6::Quick prodcore)

set_target_properties(prodpanel-mobile PROPERTIES
    QT_ANDROID_PACKAGE_NAME io.github.diegobarreramilla.prodpanel
    QT_ANDROID_APP_NAME ProdPanel
    QT_ANDROID_VERSION_NAME 0.1.0
    QT_ANDROID_VERSION_CODE 1
    QT_ANDROID_MIN_SDK_VERSION 28
    QT_ANDROID_TARGET_SDK_VERSION 36
    QT_ANDROID_EXTRA_LIBS ${PRODCORE})
# The core opens its own sockets, so Qt cannot tell that the app needs these.
qt_add_android_permission(prodpanel-mobile NAME android.permission.INTERNET)
qt_add_android_permission(prodpanel-mobile NAME android.permission.ACCESS_NETWORK_STATE)
