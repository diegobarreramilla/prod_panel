cmake_minimum_required(VERSION 3.21)
project(prodpanel-ui LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Qt6 6.6 REQUIRED COMPONENTS Quick Network)
qt_standard_project_setup(REQUIRES 6.6)
qt_policy(SET QTP0004 NEW)

if(NOT WIN32)
    find_package(LayerShellQt QUIET)      # panel sobre el fondo (Wayland)
    find_package(KF6WindowSystem QUIET)   # desenfoque en KWin
endif()

if(WIN32)
    set(STANDALONE standalone_windows.cpp)
else()
    set(STANDALONE standalone_none.cpp)
endif()
qt_add_executable(prodpanel-ui main.cpp backend.h backend.cpp panelwindow.h panelwindow.cpp standalone.h ${STANDALONE})
if(WIN32)
    enable_language(RC)
    target_sources(prodpanel-ui PRIVATE panelwindow_windows.cpp windows.rc)
    set_target_properties(prodpanel-ui PROPERTIES WIN32_EXECUTABLE TRUE) # sin consola
endif()
file(GLOB_RECURSE QML_FILES RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS qml/*.qml)
qt_add_qml_module(prodpanel-ui URI ProdPanel QML_FILES ${QML_FILES})

# Añadir un idioma es añadir un archivo aquí.
file(GLOB LOCALES RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS locales/*.json)
qt_add_resources(prodpanel-ui locales PREFIX "/" FILES ${LOCALES})

target_link_libraries(prodpanel-ui PRIVATE Qt6::Quick Qt6::Network)

if(TARGET LayerShellQt::Interface)
    target_link_libraries(prodpanel-ui PRIVATE LayerShellQt::Interface)
    target_compile_definitions(prodpanel-ui PRIVATE HAVE_LAYERSHELL)
elseif(NOT WIN32)
    message(WARNING "LayerShellQt no encontrado: en Wayland el panel será una ventana normal")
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
endif()
