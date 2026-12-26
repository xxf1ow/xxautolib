#[=[
libSRTP 静态库，通过上游 CMake Config 提供 autolib::libsrtp。
OpenSSL 由消费环境提供，Windows 和 macOS 使用静态库。
]=]

if(TARGET autolib::libsrtp)
    return()
endif()

function(_autolib_libsrtp_find_openssl)
    if(WIN32 OR APPLE)
        set(OPENSSL_USE_STATIC_LIBS TRUE)
    endif()
    find_package(OpenSSL REQUIRED COMPONENTS Crypto)
    set_property(TARGET OpenSSL::Crypto PROPERTY IMPORTED_GLOBAL TRUE)
endfunction()
if(NOT TARGET OpenSSL::Crypto)
    _autolib_libsrtp_find_openssl()
endif()
set(libSRTP_DIR "${CMAKE_CURRENT_LIST_DIR}/lib/cmake/libSRTP")
find_package(libSRTP CONFIG REQUIRED PATHS "${libSRTP_DIR}" NO_DEFAULT_PATH)
set_property(TARGET libSRTP::srtp2 PROPERTY IMPORTED_GLOBAL TRUE)

add_library(autolib::libsrtp INTERFACE IMPORTED GLOBAL)
target_link_libraries(autolib::libsrtp INTERFACE libSRTP::srtp2)
