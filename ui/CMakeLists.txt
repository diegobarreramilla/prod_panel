cmake_minimum_required(VERSION 3.21)
project(prodpanel-ui LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Qt6 6.6 REQUIRED COMPONENTS Quick Network)
qt_standard_project_setup(REQUIRES 6.6)
qt_policy(SET QTP0004 NEW)

# The Android app: the same QML module, with the phone's screens and the Go
# core (make android-core) inside instead of a daemon behind a socket.
if(ANDROID)
    set(PRODCORE ${CMAKE_CURRENT_SOURCE_DIR}/../build/android/${CMAKE_ANDROID_ARCH_ABI}/libprodcore.so)
    if(NOT EXISTS ${PRODCORE})
        message(FATAL_ERROR "Falta ${PRODCORE}: ejecuta make android-core")
    endif()
    # The app's version: make android ANDROID_VERSION=1.2.3. Play needs a
    # larger version code in each upload: 1.2.3 is 10203.
    set(PRODPANEL_ANDROID_VERSION 0.1.0 CACHE STRING "Android app version, x.y.z")
    if(NOT PRODPANEL_ANDROID_VERSION MATCHES "^([0-9]+)\\.([0-9]+)\\.([0-9]+)$")
        message(FATAL_ERROR "PRODPANEL_ANDROID_VERSION debe ser x.y.z: ${PRODPANEL_ANDROID_VERSION}")
    endif()
    math(EXPR PRODPANEL_ANDROID_CODE "${CMAKE_MATCH_1} * 10000 + ${CMAKE_MATCH_2} * 100 + ${CMAKE_MATCH_3}")

    add_library(prodcore SHARED IMPORTED)
    set_target_properties(prodcore PROPERTIES IMPORTED_LOCATION ${PRODCORE})

    qt_add_executable(prodpanel-mobile mobile/main.cpp mobile/corebackend.h mobile/corebackend.cpp)
    # Desktop-only windows and settings stay out.
    file(GLOB_RECURSE QML_FILES RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS qml/*.qml)
    list(FILTER QML_FILES EXCLUDE REGEX "^qml/(settings/|Main\\.qml|Settings\\.qml|TaskEditor\\.qml)")
    qt_add_qml_module(prodpanel-mobile URI ProdPanel QML_FILES ${QML_FILES})
    file(GLOB LOCALES RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS locales/*.json)
    qt_add_resources(prodpanel-mobile locales PREFIX "/" FILES ${LOCALES})
    # The licenses, for Settings → About (scripts/android-notice.sh).
    qt_add_resources(prodpanel-mobile notice PREFIX "/" BASE mobile FILES mobile/NOTICE.txt)
    target_compile_definitions(prodpanel-mobile PRIVATE PRODPANEL_VERSION="${PRODPANEL_ANDROID_VERSION}")
    target_link_libraries(prodpanel-mobile PRIVATE Qt6::Quick prodcore)
    # Scan only the module's own copy for imports: ui/qml also holds the
    # desktop's settings, which would bring every Qt Quick Controls style, the
    # dialogs and more (about 25 MB). Qt adds the source folders through an
    # internal property; scripts/android-check.py fails if they come back.
    function(prodpanel_mobile_qml_root)
        set_target_properties(prodpanel-mobile PROPERTIES
            QT_QML_ROOT_PATH ${CMAKE_CURRENT_BINARY_DIR}/ProdPanel
            _qt_internal_qml_root_path ${CMAKE_CURRENT_BINARY_DIR}/ProdPanel
            _qt_android_native_qml_root_paths ${CMAKE_CURRENT_BINARY_DIR}/ProdPanel)
    endfunction()
    # Twice: Qt's own deferred finalizer appends the folders first.
    cmake_language(DEFER CALL cmake_language DEFER CALL prodpanel_mobile_qml_root)

    set_target_properties(prodpanel-mobile PROPERTIES
        QT_ANDROID_PACKAGE_SOURCE_DIR ${CMAKE_CURRENT_SOURCE_DIR}/../android
        QT_ANDROID_PACKAGE_NAME io.github.diegobarreramilla.prodpanel
        QT_ANDROID_APP_NAME ProdPanel
        QT_ANDROID_VERSION_NAME ${PRODPANEL_ANDROID_VERSION}
        QT_ANDROID_VERSION_CODE ${PRODPANEL_ANDROID_CODE}
        QT_ANDROID_MIN_SDK_VERSION 28
        QT_ANDROID_TARGET_SDK_VERSION 36
        QT_ANDROID_EXTRA_LIBS ${PRODCORE})
    return()
endif()

if(NOT WIN32)
    find_package(LayerShellQt QUIET)      # panel sobre el fondo (Wayland)
    find_package(KF6WindowSystem QUIET)   # desenfoque en KWin
endif()

if(WIN32)
    set(STANDALONE standalone.cpp standalone_windows.cpp)
else()
    set(STANDALONE standalone.cpp standalone_unix.cpp)
endif()
qt_add_executable(prodpanel-ui main.cpp backend.h backend.cpp panelwindow.h panelwindow.cpp standalone.h ${STANDALONE})
if(WIN32)
    enable_language(RC)
    target_sources(prodpanel-ui PRIVATE panelwindow_windows.cpp windows.rc)
    set_target_properties(prodpanel-ui PROPERTIES WIN32_EXECUTABLE TRUE) # sin consola
endif()
file(GLOB_RECURSE QML_FILES RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS qml/*.qml)
list(FILTER QML_FILES EXCLUDE REGEX "^qml/mobile/")
qt_add_qml_module(prodpanel-ui URI ProdPanel QML_FILES ${QML_FILES})

# Añadir un idioma es añadir un archivo aquí.
file(GLOB LOCALES RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS locales/*.json)
qt_add_resources(prodpanel-ui locales PREFIX "/" FILES ${LOCALES})

target_link_libraries(prodpanel-ui PRIVATE Qt6::Quick Qt6::Network)

if(TARGET LayerShellQt::Interface)
    target_link_libraries(prodpanel-ui PRIVATE LayerShellQt::Interface)
    target_compile_definitions(prodpanel-ui PRIVATE HAVE_LAYERSHELL)
    # Distributions ship versions from 6.0 on; newer ones add these.
    include(CheckCXXSourceCompiles)
    set(CMAKE_REQUIRED_LIBRARIES LayerShellQt::Interface Qt6::Gui)
    check_cxx_source_compiles("#include <LayerShellQt/Window>
        int main() { LayerShellQt::Window::get(nullptr)->setActivateOnShow(false); }" HAVE_LAYERSHELL_ACTIVATE)
    check_cxx_source_compiles("#include <LayerShellQt/Window>
        int main() { LayerShellQt::Window::get(nullptr)->setScreen(nullptr); }" HAVE_LAYERSHELL_SCREEN)
    foreach(name ACTIVATE SCREEN)
        if(HAVE_LAYERSHELL_${name})
            target_compile_definitions(prodpanel-ui PRIVATE HAVE_LAYERSHELL_${name})
        endif()
    endforeach()
    unset(CMAKE_REQUIRED_LIBRARIES)
elseif(NOT WIN32)
    message(WARNING "LayerShellQt no encontrado: en Wayland el panel será una ventana normal")
endif()
find_package(PkgConfig QUIET)
if(PkgConfig_FOUND AND NOT WIN32)
    pkg_check_modules(XCB IMPORTED_TARGET xcb)
endif()
if(TARGET PkgConfig::XCB)
    target_sources(prodpanel-ui PRIVATE panelwindow_x11.cpp)
    target_link_libraries(prodpanel-ui PRIVATE PkgConfig::XCB)
    target_compile_definitions(prodpanel-ui PRIVATE HAVE_X11)
endif()
if(TARGET KF6::WindowSystem)
    target_link_libraries(prodpanel-ui PRIVATE KF6::WindowSystem)
    target_compile_definitions(prodpanel-ui PRIVATE HAVE_KWINDOWSYSTEM)
endif()

install(TARGETS prodpanel-ui RUNTIME DESTINATION bin)

option(PRODPANEL_TESTS "Compilar las pruebas" OFF)
if(PRODPANEL_TESTS)
    find_package(Qt6 REQUIRED COMPONENTS Test)
    enable_testing()
    qt_add_executable(tst_backend tests/tst_backend.cpp backend.h backend.cpp standalone.h ${STANDALONE})
    target_link_libraries(tst_backend PRIVATE Qt6::Qml Qt6::Network Qt6::Test)
    add_test(NAME backend COMMAND tst_backend)
    # The QML logic with no window: tests/tst_*.qml.
    find_package(Qt6 REQUIRED COMPONENTS QuickTest)
    qt_add_executable(tst_qml tests/tst_qml.cpp)
    target_link_libraries(tst_qml PRIVATE Qt6::QuickTest)
    add_test(NAME qml COMMAND tst_qml -input ${CMAKE_CURRENT_SOURCE_DIR}/tests)
    set_tests_properties(qml PROPERTIES ENVIRONMENT "QT_QPA_PLATFORM=offscreen")
endif()
