cmake_minimum_required(VERSION 3.20)
project(w3rmi_loader C RC)

add_library(dinput8 SHARED proxy.c)
set_target_properties(dinput8 PROPERTIES OUTPUT_NAME dinput8 PREFIX "")
target_compile_definitions(dinput8 PRIVATE WIN32_LEAN_AND_MEAN NOMINMAX)

# Static CRT: the loader must not depend on a VC++ redist being in the (Proton) prefix.
if(MSVC)
    set_property(TARGET dinput8 PROPERTY MSVC_RUNTIME_LIBRARY "MultiThreaded$<$<CONFIG:Debug>:Debug>")
    target_link_options(dinput8 PRIVATE "/DEF:${CMAKE_CURRENT_SOURCE_DIR}/proxy.def")
else()
    target_sources(dinput8 PRIVATE proxy.def)
    target_link_options(dinput8 PRIVATE -static)
endif()

set(W3RMI_REPO_ROOT "${CMAKE_CURRENT_SOURCE_DIR}/..")
set_property(DIRECTORY APPEND PROPERTY CMAKE_CONFIGURE_DEPENDS "${W3RMI_REPO_ROOT}/versioninfo.json")
file(READ "${W3RMI_REPO_ROOT}/versioninfo.json" W3RMI_VERSIONINFO)

foreach(field Comments CompanyName FileVersion InternalName LegalCopyright LegalTrademarks PrivateBuild ProductName ProductVersion SpecialBuild)
    string(JSON W3RMI_${field} GET "${W3RMI_VERSIONINFO}" StringFileInfo ${field})
endforeach()

foreach(version FileVersion ProductVersion)
    set(numbers "")

    foreach(part Major Minor Patch Build)
        string(JSON number GET "${W3RMI_VERSIONINFO}" FixedFileInfo ${version} ${part})
        list(APPEND numbers ${number})
    endforeach()

    list(JOIN numbers "," W3RMI_FIXED_${version})
endforeach()

if(DEFINED W3RMI_VERSION)
    set(W3RMI_FileVersion "${W3RMI_VERSION}")
    set(W3RMI_ProductVersion "${W3RMI_VERSION}")
    set(W3RMI_FIXED_FileVersion "${W3RMI_FIXED_VERSION}")
    set(W3RMI_FIXED_ProductVersion "${W3RMI_FIXED_VERSION}")
endif()

string(JSON W3RMI_LANG_ID GET "${W3RMI_VERSIONINFO}" VarFileInfo Translation LangID)
string(JSON W3RMI_CHARSET_ID GET "${W3RMI_VERSIONINFO}" VarFileInfo Translation CharsetID)
string(JSON W3RMI_ICON_PATH ERROR_VARIABLE W3RMI_ICON_MISSING GET "${W3RMI_VERSIONINFO}" IconPath)

if(W3RMI_ICON_MISSING)
    set(W3RMI_ICON_LINE "")
else()
    cmake_path(ABSOLUTE_PATH W3RMI_ICON_PATH BASE_DIRECTORY "${W3RMI_REPO_ROOT}" NORMALIZE)
    set(W3RMI_ICON_LINE "1 ICON \"${W3RMI_ICON_PATH}\"")
endif()

configure_file(version.rc.in "${CMAKE_CURRENT_BINARY_DIR}/version.rc" @ONLY)
target_sources(dinput8 PRIVATE "${CMAKE_CURRENT_BINARY_DIR}/version.rc")

add_custom_command(TARGET dinput8 POST_BUILD
    COMMAND ${CMAKE_COMMAND} -E copy_if_different
    $<TARGET_FILE:dinput8>
    "${W3RMI_REPO_ROOT}/dist/dinput8.dll")
