#[=[
ZLMediaKit C SDK，对外目标为 autolib::zlmediakit。
Windows 的导入库位于 lib，运行用 DLL 位于 bin。
]=]

if(TARGET autolib::zlmediakit)
    return()
endif()

find_library(_autolib_zlmediakit_library NAMES mk_api
    PATHS "${CMAKE_CURRENT_LIST_DIR}/lib" NO_DEFAULT_PATH NO_CACHE REQUIRED)

add_library(_autolib_zlmediakit_sdk SHARED IMPORTED GLOBAL)
if(WIN32)
    find_file(_autolib_zlmediakit_dll NAMES mk_api.dll
        PATHS "${CMAKE_CURRENT_LIST_DIR}/bin" NO_DEFAULT_PATH NO_CACHE REQUIRED)
    set_target_properties(_autolib_zlmediakit_sdk PROPERTIES
        IMPORTED_IMPLIB "${_autolib_zlmediakit_library}"
        IMPORTED_LOCATION "${_autolib_zlmediakit_dll}")
else()
    set_property(TARGET _autolib_zlmediakit_sdk PROPERTY IMPORTED_LOCATION "${_autolib_zlmediakit_library}")
endif()

add_library(autolib::zlmediakit INTERFACE IMPORTED GLOBAL)
target_include_directories(autolib::zlmediakit INTERFACE "${CMAKE_CURRENT_LIST_DIR}/include")
target_link_libraries(autolib::zlmediakit INTERFACE _autolib_zlmediakit_sdk)
