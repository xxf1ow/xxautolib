#[=[
ONNX Runtime：CPU 模型推理运行库，通过 find_library 查找本包库文件。
公共目标为 autolib::onnxruntime。Windows 运行时须能从本包 lib 目录加载 DLL。
#]=]

if(TARGET autolib::onnxruntime)
    return()
endif()

find_library(_autolib_onnxruntime_1282_library NAMES onnxruntime
    PATHS "${CMAKE_CURRENT_LIST_DIR}/lib" NO_DEFAULT_PATH REQUIRED)

add_library(autolib::onnxruntime INTERFACE IMPORTED GLOBAL)
target_include_directories(autolib::onnxruntime INTERFACE "${CMAKE_CURRENT_LIST_DIR}/include")
target_link_libraries(autolib::onnxruntime INTERFACE "${_autolib_onnxruntime_1282_library}")
unset(_autolib_onnxruntime_1282_library CACHE)
