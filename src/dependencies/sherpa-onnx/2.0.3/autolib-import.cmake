#[=[
sherpa-onnx：静态 CPU 语音库，封装原生 C++ Core 及其静态依赖。
公共目标为 autolib::sherpa-onnx，传递独立的 ONNX Runtime 和 Eigen。
#]=]

if(TARGET autolib::sherpa-onnx)
    return()
endif()

add_library(autolib::sherpa-onnx INTERFACE IMPORTED GLOBAL)
target_include_directories(autolib::sherpa-onnx INTERFACE "${CMAKE_CURRENT_LIST_DIR}/include")
target_compile_features(autolib::sherpa-onnx INTERFACE cxx_std_17)

foreach(_autolib_sherpa_archive IN ITEMS
    sherpa-onnx-core
    kaldi-hmm-gmm-core
    kaldi-native-io-core
    kaldi-decoder-core
    sherpa-onnx-kaldifst-core
    sherpa-onnx-fstfar
    sherpa-onnx-fst
    kaldi-native-fbank-core
    kissfft-float
    ssentencepiece_core
    utf8proc)
    find_library(_autolib_sherpa_archive_file NAMES "${_autolib_sherpa_archive}"
        PATHS "${CMAKE_CURRENT_LIST_DIR}/lib" NO_DEFAULT_PATH REQUIRED)
    target_link_libraries(autolib::sherpa-onnx INTERFACE "${_autolib_sherpa_archive_file}")
    unset(_autolib_sherpa_archive_file CACHE)
endforeach()

target_link_libraries(autolib::sherpa-onnx INTERFACE autolib::onnxruntime autolib::eigen)

if(WIN32)
    # 保持 OpenFst 公开头与上游 Windows 静态构建使用的编译定义一致。
    target_compile_definitions(autolib::sherpa-onnx INTERFACE FST_NO_DYNAMIC_LINKING NOMINMAX)
elseif(CMAKE_SYSTEM_NAME STREQUAL "Linux")
    find_package(Threads REQUIRED)
    target_link_libraries(autolib::sherpa-onnx INTERFACE m ${CMAKE_DL_LIBS} Threads::Threads)
elseif(APPLE)
    target_link_libraries(autolib::sherpa-onnx INTERFACE "-framework Foundation")
endif()
