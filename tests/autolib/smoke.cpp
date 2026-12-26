#ifdef AUTOLIB_PYBIND_MODULE
#include <pybind11/pybind11.h>
PYBIND11_MODULE(autolib_binding, module)
{
    module.def("add", [](int left, int right) { return left + right; });
}
#else
#ifdef AUTOLIB_TEST_VISP
#include <cmath>
#include <visp3/core/vpHomogeneousMatrix.h>
#include <visp3/visual_features/vpFeatureTranslation.h>
#include <visp3/vs/vpServo.h>
#endif
#ifdef AUTOLIB_TEST_QUEUE
#include <queue/readerwriterqueue.h>
#endif
#ifdef AUTOLIB_TEST_LZ4
#include <lz4.h>
#endif
#ifdef AUTOLIB_TEST_ZLMEDIAKIT
#include <mk_mediakit.h>
#endif
#if defined(AUTOLIB_TEST_LIBSRTP) && !defined(AUTOLIB_TEST_ZLMEDIAKIT)
#include <srtp2/srtp.h>
#endif
#ifdef AUTOLIB_TEST_FLANN
#include <flann/flann.h>
#include <flann/flann.hpp>
#ifdef __APPLE__
#ifndef _OPENMP
#error "Darwin FLANN must expose its OpenMP compile requirements"
#endif
#include <omp.h>
#endif
#endif

#ifdef AUTOLIB_TEST_LZ4
#include <cstring>
#endif
#ifdef AUTOLIB_TEST_EIGEN
#include <Eigen/Core>
#include <string>
#endif
#ifdef AUTOLIB_TEST_FREETYPE
#include <ft2build.h>
#include FT_FREETYPE_H
#endif
#ifdef AUTOLIB_TEST_HARFBUZZ
#include <hb.h>
#endif
#ifdef AUTOLIB_TEST_LIBUSB
#include <libusb.h>
#endif
#ifdef AUTOLIB_TEST_NLOHMANN
#include <nlohmann/json.hpp>
#endif
#ifdef AUTOLIB_TEST_OPENCV
#include <opencv2/core.hpp>
#include <opencv2/freetype.hpp>
#endif
#ifdef AUTOLIB_TEST_FFMPEG
extern "C" {
#include <libavcodec/avcodec.h>
#include <libavformat/avformat.h>
#include <libavutil/avutil.h>
#include <libswresample/swresample.h>
#include <libswscale/swscale.h>
}
#endif
#ifdef AUTOLIB_TEST_LIBREALSENSE
#include <librealsense2/rs.hpp>
#endif
#ifdef AUTOLIB_TEST_ONNXRUNTIME
#include <onnxruntime_c_api.h>
#endif
#ifdef AUTOLIB_TEST_ASIO
#include <asio.hpp>
#endif
#ifdef AUTOLIB_TEST_CLIPPER2
#include <clipper2/clipper.h>
#endif
#ifdef AUTOLIB_TEST_CPP_HTTPLIB
#include <cpp-httplib/httplib.h>
#endif
#ifdef AUTOLIB_TEST_EXPECTED
#include <tl/expected.hpp>
#endif
#ifdef AUTOLIB_TEST_GTEST
#include <gtest/gtest.h>
TEST(AutolibPackage, AssertionRuns) { EXPECT_EQ(6 * 7, 42); }
#endif
#ifdef AUTOLIB_TEST_LIBZMQ
#include <zmq.h>
#endif
#ifdef AUTOLIB_TEST_NATIVEFILEDIALOG_EXTENDED
#include <nfd.h>
#endif
#ifdef AUTOLIB_TEST_ONETBB
#include <oneapi/tbb/parallel_reduce.h>
#include <oneapi/tbb/blocked_range.h>
#endif
#ifdef AUTOLIB_TEST_PORTAUDIO
#include <portaudio.h>
#endif
#ifdef AUTOLIB_TEST_RUCKIG
#include <cmath>
#include <ruckig/ruckig.hpp>
#endif
#ifdef AUTOLIB_TEST_SDL3
#include <SDL3/SDL.h>
#endif
#ifdef AUTOLIB_TEST_SHERPA_ONNX
#include <string>
#include <sherpa-onnx/csrc/offline-speaker-diarization.h>
#include <sherpa-onnx/csrc/offline-tts.h>
#endif
#ifdef AUTOLIB_TEST_SPDLOG
#include <spdlog/details/os.h>
#include <spdlog/spdlog.h>
#include <spdlog/sinks/ostream_sink.h>
#include <sstream>
#endif
#ifdef AUTOLIB_TEST_YAML_CPP
#include <yaml-cpp/yaml.h>
#endif
#ifdef AUTOLIB_TEST_ZLIB
#include <zlib.h>
#endif
#ifdef AUTOLIB_TEST_BOOST
#include <boost/filesystem/path.hpp>
#include <boost/regex.hpp>
#ifdef __APPLE__
#include <boost/iostreams/copy.hpp>
#include <boost/iostreams/filter/zlib.hpp>
#include <boost/iostreams/filtering_stream.hpp>
#include <sstream>
#endif
#endif
#ifdef AUTOLIB_TEST_WEBSOCKETPP
#ifdef AUTOLIB_TEST_WEBSOCKETPP_ASIO
#include <websocketpp/config/asio_no_tls_client.hpp>
#else
#include <websocketpp/config/core_client.hpp>
#endif
#include <websocketpp/client.hpp>
#endif
#ifdef AUTOLIB_TEST_IMGUI
#include <imgui.h>
#endif
#ifdef AUTOLIB_TEST_PCL
#include <pcl/point_types.h>
#include <pcl/search/kdtree.h>
#endif
#include <filesystem>
#include <iostream>
#include <system_error>

#ifdef _WIN32
#include <windows.h>
#else
#include <dlfcn.h>
#endif

#if defined(AUTOLIB_TEST_FFMPEG) || defined(AUTOLIB_TEST_FLANN) || defined(AUTOLIB_TEST_OPENCV) || defined(AUTOLIB_TEST_LIBREALSENSE) || defined(AUTOLIB_TEST_ONNXRUNTIME)
namespace
{
#ifdef _WIN32
// 未声明 dllimport 的 API 可能返回 EXE 跳板；仅查询已加载 DLL 的导出，不额外加载运行库。
FARPROC loaded_export(const wchar_t *library, const char *symbol)
{
    const auto module = GetModuleHandleW(library);
    return module ? GetProcAddress(module, symbol) : nullptr;
}
#endif

bool check_runtime(const char *name, const void *address, const char *expected_root)
{
    std::filesystem::path module_path;
#ifdef _WIN32
    HMODULE module = nullptr;
    if (!GetModuleHandleExW(GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS | GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT,
                           reinterpret_cast<LPCWSTR>(address), &module))
        return false;
    wchar_t filename[32768] = {};
    const auto length = GetModuleFileNameW(module, filename, 32768);
    if (length == 0 || length == 32768)
        return false;
    module_path = filename;
#else
    Dl_info module = {};
    if (!dladdr(address, &module) || !module.dli_fname)
        return false;
    module_path = module.dli_fname;
#endif
    std::error_code error;
    const auto actual_path = std::filesystem::canonical(module_path, error);
    if (error)
        return false;
    const auto root = std::filesystem::canonical(expected_root, error);
    if (error)
        return false;
    const auto utf8_path = actual_path.generic_u8string();
    std::cout << "runtime_" << name << '=' << std::string(utf8_path.begin(), utf8_path.end()) << '\n';
    const auto relative = actual_path.lexically_relative(root);
    return !relative.empty() && !relative.is_absolute() && *relative.begin() != "..";
}
}
#endif

int main()
{
#if defined(AUTOLIB_TEST_ONNXRUNTIME) && defined(_WIN32)
    const auto ort = OrtGetApiBase();
    if (!ort) {
        std::cerr << "ONNX Runtime did not return an API base\n";
        return 21;
    }
    std::cout << "onnxruntime_version=" << ort->GetVersionString() << '\n';
    if (!check_runtime("onnxruntime", reinterpret_cast<const void *>(ort->GetApi), AUTOLIB_EXPECT_ONNXRUNTIME_ROOT)) {
        std::cerr << "ONNX Runtime did not load from " << AUTOLIB_EXPECT_ONNXRUNTIME_ROOT << '\n';
        return 22;
    }
    if (!ort->GetApi(ORT_API_VERSION)) {
        std::cerr << "ONNX Runtime API " << ORT_API_VERSION << " is unavailable\n";
        return 21;
    }
#endif
#ifdef AUTOLIB_TEST_FFMPEG
    if ((avcodec_version() >> 16) != LIBAVCODEC_VERSION_MAJOR
        || (avformat_version() >> 16) != LIBAVFORMAT_VERSION_MAJOR
        || (avutil_version() >> 16) != LIBAVUTIL_VERSION_MAJOR
        || (swresample_version() >> 16) != LIBSWRESAMPLE_VERSION_MAJOR
        || (swscale_version() >> 16) != LIBSWSCALE_VERSION_MAJOR
        || !av_find_input_format("rtsp")
        || !avcodec_find_decoder(AV_CODEC_ID_H264) || !avcodec_find_decoder(AV_CODEC_ID_HEVC)
        || !avcodec_find_encoder(AV_CODEC_ID_MPEG4) || !avcodec_find_encoder(AV_CODEC_ID_MJPEG))
        return 66;
#ifdef _WIN32
    const auto ffmpeg_address = loaded_export(AUTOLIB_AVCODEC_DLL, "avcodec_version");
#else
    const auto ffmpeg_address = &avcodec_version;
#endif
    if (!ffmpeg_address || !check_runtime("ffmpeg", reinterpret_cast<const void *>(ffmpeg_address), AUTOLIB_EXPECT_FFMPEG_ROOT))
        return 67;
#endif
#ifdef AUTOLIB_TEST_BOOST
    if (!boost::regex_match(std::string("answer42"), boost::regex("answer[0-9]+"))
        || boost::filesystem::path("/one/../two").lexically_normal().generic_string() != "/two")
        return 42;
#ifdef __APPLE__
    {
        const std::string boost_input = "Boost Iostreams zlib delivery";
        std::ostringstream compressed;
        {
            boost::iostreams::filtering_ostream encoder;
            encoder.push(boost::iostreams::zlib_compressor());
            encoder.push(compressed);
            encoder << boost_input;
        }
        std::istringstream encoded(compressed.str());
        boost::iostreams::filtering_istream decoder;
        decoder.push(boost::iostreams::zlib_decompressor());
        decoder.push(encoded);
        std::ostringstream restored;
        boost::iostreams::copy(decoder, restored);
        if (restored.str() != boost_input)
            return 48;
    }
#endif
#endif
#ifdef AUTOLIB_TEST_WEBSOCKETPP
#ifdef AUTOLIB_TEST_WEBSOCKETPP_ASIO
    websocketpp::client<websocketpp::config::asio_client> client;
    client.init_asio();
#else
    websocketpp::client<websocketpp::config::core_client> client;
#endif
    websocketpp::lib::error_code connection_error;
    const auto connection = client.get_connection("ws://127.0.0.1:1/acceptance", connection_error);
    if (connection_error || !connection || connection->get_uri()->get_resource() != "/acceptance")
        return 43;
#endif
#ifdef AUTOLIB_TEST_IMGUI
    auto *gui_context = ImGui::CreateContext();
    if (!gui_context)
        return 44;
    float hue = 0, saturation = 0, brightness = 0;
    ImGui::ColorConvertRGBtoHSV(0, 1, 0, hue, saturation, brightness);
    ImGui::DestroyContext(gui_context);
    if (hue < 0.333f || hue > 0.334f || saturation != 1 || brightness != 1)
        return 45;
#endif
#ifdef AUTOLIB_TEST_PCL
    pcl::PointCloud<pcl::PointXYZ>::Ptr cloud(new pcl::PointCloud<pcl::PointXYZ>);
    cloud->push_back(pcl::PointXYZ(0, 0, 0));
    cloud->push_back(pcl::PointXYZ(1, 1, 1));
    cloud->push_back(pcl::PointXYZ(2, 2, 2));
    pcl::search::KdTree<pcl::PointXYZ> tree;
    tree.setInputCloud(cloud);
    std::vector<int> pcl_neighbors(1);
    std::vector<float> pcl_distances(1);
    if (tree.nearestKSearch((*cloud)[1], 1, pcl_neighbors, pcl_distances) != 1
        || pcl_neighbors[0] != 1 || pcl_distances[0] != 0)
        return 46;
#endif
#ifdef AUTOLIB_TEST_VISP
    vpFeatureTranslation translation(vpFeatureTranslation::cdMc), desired_translation(vpFeatureTranslation::cdMc);
    translation.buildFrom(vpHomogeneousMatrix(0.01, 0, 0, 0, 0, 0));
    vpServo servo;
    servo.setServo(vpServo::EYEINHAND_CAMERA);
    servo.setInteractionMatrixType(vpServo::CURRENT);
    servo.setLambda(0.5);
    servo.addFeature(translation, desired_translation);
    const auto velocity = servo.computeControlLaw();
    if (velocity.size() != 6 || !std::isfinite(velocity[0]) || std::abs(velocity[0] + 0.005) > 1e-9)
        return 47;
#endif
#ifdef AUTOLIB_TEST_ASIO
    asio::io_context io;
    int posted_value = 0;
    asio::post(io, [&] { posted_value = 42; });
    if (io.run() != 1 || posted_value != 42)
        return 21;
#endif
#ifdef AUTOLIB_TEST_CLIPPER2
    const Clipper2Lib::Paths64 subject = {{{0, 0}, {10, 0}, {10, 10}, {0, 10}}};
    const Clipper2Lib::Paths64 clip = {{{5, 0}, {15, 0}, {15, 10}, {5, 10}}};
    const auto intersection = Clipper2Lib::Intersect(subject, clip, Clipper2Lib::FillRule::NonZero);
    if (Clipper2Lib::Area(intersection) != 50)
        return 22;
#endif
#ifdef AUTOLIB_TEST_CPP_HTTPLIB
    httplib::Response response;
    response.set_content("verified response", "text/plain");
    if (response.body != "verified response" || response.get_header_value("Content-Type") != "text/plain")
        return 23;
#endif
#ifdef AUTOLIB_TEST_EXPECTED
    const tl::expected<int, int> success = 42;
    const tl::expected<int, int> failure = tl::unexpected<int>(7);
    if (!success || *success != 42 || failure || failure.error() != 7)
        return 24;
#endif
#ifdef AUTOLIB_TEST_GTEST
    testing::InitGoogleTest();
    if (RUN_ALL_TESTS() != 0)
        return 25;
#endif
#ifdef AUTOLIB_TEST_LIBZMQ
    void *context = zmq_ctx_new();
    if (!context)
        return 26;
    void *sender = zmq_socket(context, ZMQ_PAIR);
    void *receiver = zmq_socket(context, ZMQ_PAIR);
    if (!sender || !receiver || zmq_bind(sender, "inproc://autolib-smoke") != 0
        || zmq_connect(receiver, "inproc://autolib-smoke") != 0)
        return 27;
    char message[4] = {};
    if (zmq_send(sender, "test", 4, 0) != 4 || zmq_recv(receiver, message, 4, 0) != 4
        || std::string(message, 4) != "test")
        return 28;
    if (zmq_close(sender) || zmq_close(receiver) || zmq_ctx_term(context))
        return 29;
#endif
#ifdef AUTOLIB_TEST_NATIVEFILEDIALOG_EXTENDED
    // GTK 初始化需要显示服务；无交互验收只检查不依赖图形环境的 API。
    NFD_ClearError();
    if (NFD_GetError() != nullptr)
        return 30;
#endif
#ifdef AUTOLIB_TEST_ONETBB
    const int sum = oneapi::tbb::parallel_reduce(oneapi::tbb::blocked_range<int>(0, 100), 0,
        [](const auto &range, int value) { for (int i = range.begin(); i != range.end(); ++i) value += i; return value; },
        [](int left, int right) { return left + right; });
    if (sum != 4950)
        return 31;
#endif
#ifdef AUTOLIB_TEST_PORTAUDIO
    if (Pa_Initialize() != paNoError)
        return 32;
    const auto host_count = Pa_GetHostApiCount();
    if (host_count < 0 || Pa_Terminate() != paNoError)
        return 33;
    std::cout << "portaudio_host_apis=" << host_count << '\n';
#endif
#ifdef AUTOLIB_TEST_RUCKIG
    {
        ruckig::InputParameter<1> input;
        input.target_position = {1.0};
        input.max_velocity = {1.0};
        input.max_acceleration = {2.0};
        input.max_jerk = {4.0};

        ruckig::Ruckig<1> generator;
        ruckig::Trajectory<1> trajectory;
        if (generator.calculate(input, trajectory) != ruckig::Result::Working)
            return 49;
        const auto duration = trajectory.get_duration();
        if (!std::isfinite(duration) || duration <= 0.0)
            return 49;
        double position = 0.0;
        trajectory.at_time(duration, position);
        if (!(std::abs(position - 1.0) < 1e-9))
            return 49;
    }
#endif
#ifdef AUTOLIB_TEST_SDL3
    SDL_Surface *surface = SDL_CreateSurface(2, 2, SDL_PIXELFORMAT_RGBA32);
    if (!surface || !SDL_FillSurfaceRect(surface, nullptr, SDL_MapSurfaceRGB(surface, 10, 20, 30)))
        return 34;
    Uint8 red = 0, green = 0, blue = 0;
    const bool read_pixel = SDL_ReadSurfacePixel(surface, 1, 1, &red, &green, &blue, nullptr);
    SDL_DestroySurface(surface);
    if (!read_pixel || red != 10 || green != 20 || blue != 30)
        return 35;
#endif
#ifdef AUTOLIB_TEST_SHERPA_ONNX
    {
        using GenerateTts = sherpa_onnx::GeneratedAudio (sherpa_onnx::OfflineTts::*)(
            const std::string&, const sherpa_onnx::GenerationConfig&,
            sherpa_onnx::GeneratedAudioCallback) const;
        using ProcessDiarization = sherpa_onnx::OfflineSpeakerDiarizationResult
            (sherpa_onnx::OfflineSpeakerDiarization::*)(
                const sherpa_onnx::OfflineStream*,
                sherpa_onnx::OfflineSpeakerDiarizationProgressCallback, void*) const;

        // Volatile references retain both link inputs without loading models.
        GenerateTts volatile generate = &sherpa_onnx::OfflineTts::Generate;
        ProcessDiarization volatile process = &sherpa_onnx::OfflineSpeakerDiarization::Process;
        if (generate == nullptr || process == nullptr)
            return 79;
    }
#endif
#ifdef AUTOLIB_TEST_SPDLOG
    std::ostringstream logged;
    auto sink = std::make_shared<spdlog::sinks::ostream_sink_mt>(logged);
    spdlog::logger logger("smoke", sink);
    logger.set_pattern("%v");
    logger.info("answer {}", 42);
    logger.flush();
    if (logged.str() != std::string("answer 42") + spdlog::details::os::default_eol)
        return 36;
#endif
#ifdef AUTOLIB_TEST_YAML_CPP
    const auto yaml = YAML::Load("answer: 42\nvalues: [1, 2, 3]\n");
    if (yaml["answer"].as<int>() != 42 || yaml["values"].size() != 3)
        return 38;
#endif
#ifdef AUTOLIB_TEST_ZLIB
    const unsigned char plain[] = "repeat repeat repeat repeat";
    unsigned char encoded[128] = {}, decoded[sizeof(plain)] = {};
    uLongf encoded_size = sizeof(encoded), decoded_size = sizeof(decoded);
    if (compress2(encoded, &encoded_size, plain, sizeof(plain), Z_BEST_COMPRESSION) != Z_OK
        || uncompress(decoded, &decoded_size, encoded, encoded_size) != Z_OK
        || decoded_size != sizeof(plain) || std::string(reinterpret_cast<char *>(decoded)) != "repeat repeat repeat repeat")
        return 39;
#endif
#ifdef AUTOLIB_TEST_FREETYPE
    FT_Library font_library = nullptr;
    if (FT_Init_FreeType(&font_library) != 0)
        return 11;
    if (FT_Done_FreeType(font_library) != 0)
        return 12;
#endif
#ifdef AUTOLIB_TEST_HARFBUZZ
    auto *buffer = hb_buffer_create();
    const bool allocated = hb_buffer_allocation_successful(buffer);
    hb_buffer_destroy(buffer);
    if (!allocated)
        return 13;
#endif
#ifdef AUTOLIB_TEST_LIBUSB
    libusb_context *usb_context = nullptr;
    if (libusb_init(&usb_context) != 0)
        return 14;
    libusb_exit(usb_context);
#endif
#ifdef AUTOLIB_TEST_NLOHMANN
    const auto document = nlohmann::json::parse(R"({"answer":42})");
    if (document.at("answer").get<int>() != 42)
        return 15;
#endif
#ifdef AUTOLIB_TEST_OPENCV
    const auto font = cv::freetype::createFreeType2();
    if (font.empty() || cv::countNonZero(cv::Mat::eye(2, 2, CV_8U)) != 2)
        return 16;
#ifdef _WIN32
    const auto opencv_address = loaded_export(AUTOLIB_OPENCV_DLL, "cvGetTickCount");
#else
    const auto opencv_address = &cv::getTickCount;
#endif
    if (!opencv_address || !check_runtime("opencv", reinterpret_cast<const void *>(opencv_address), AUTOLIB_EXPECT_OPENCV_ROOT))
        return 17;
#endif
#ifdef AUTOLIB_TEST_LIBREALSENSE
    rs2::config camera_config;
    camera_config.disable_all_streams();
#ifdef _WIN32
    const auto realsense_address = loaded_export(AUTOLIB_LIBREALSENSE_DLL, "rs2_get_api_version");
#else
    const auto realsense_address = &rs2_get_api_version;
#endif
    if (!realsense_address || !check_runtime("librealsense", reinterpret_cast<const void *>(realsense_address), AUTOLIB_EXPECT_LIBREALSENSE_ROOT))
        return 18;
#endif
#ifdef AUTOLIB_TEST_EIGEN
#ifdef EIGEN_PATCH_VERSION
    const auto eigen_version = std::to_string(EIGEN_MAJOR_VERSION) + "." + std::to_string(EIGEN_MINOR_VERSION) + "." + std::to_string(EIGEN_PATCH_VERSION);
#else
    const auto eigen_version = std::to_string(EIGEN_WORLD_VERSION) + "." + std::to_string(EIGEN_MAJOR_VERSION) + "." + std::to_string(EIGEN_MINOR_VERSION);
#endif
    std::cout << "eigen_version=" << eigen_version << '\n';
    if (eigen_version != AUTOLIB_EXPECT_EIGEN_VERSION)
        return 9;
    Eigen::Matrix2i matrix;
    matrix << 1, 2, 3, 4;
    if ((matrix * matrix).eval()(1, 1) != 22)
        return 10;
#endif
#ifdef AUTOLIB_TEST_QUEUE
    moodycamel::ReaderWriterQueue<int> queue;
    int value = 0;
    if (!queue.enqueue(17) || !queue.try_dequeue(value) || value != 17)
        return 1;
#endif

#ifdef AUTOLIB_TEST_LZ4
    const char input[] = "relocatable lz4 bytes: relocatable lz4 bytes";
    char compressed[LZ4_COMPRESSBOUND(sizeof(input))] = {};
    char restored[sizeof(input)] = {};
    const int compressed_size = LZ4_compress_default(input, compressed, sizeof(input), sizeof(compressed));
    if (compressed_size <= 0 || LZ4_decompress_safe(compressed, restored, compressed_size, sizeof(restored)) != sizeof(input)
        || std::memcmp(input, restored, sizeof(input)) != 0)
        return 2;
#endif

#ifdef AUTOLIB_TEST_FLANN
#ifdef __APPLE__
    int workers = 0;
#pragma omp parallel num_threads(2) reduction(+:workers)
    workers += 1;
    if (workers != 2 || !check_runtime("flann OpenMP", reinterpret_cast<const void *>(&omp_get_max_threads), AUTOLIB_EXPECT_FLANN_ROOT))
        return 9;
#endif
    float dataset[] = {0, 0, 1, 1, 2, 2};
    float speedup = 0;
    auto parameters = DEFAULT_FLANN_PARAMETERS;
    parameters.algorithm = flann::FLANN_INDEX_LINEAR;
    parameters.cores = 1;
    const auto index = flann_build_index_float(dataset, 3, 2, &speedup, &parameters);
    if (!index)
        return 3;
    if (flann_free_index_float(index, &parameters) < 0)
        return 4;

    flann::Matrix<float> points(dataset, 3, 2);
    flann::Index<flann::L2<float>> cpp_index(points, flann::LinearIndexParams());
    cpp_index.buildIndex();
    float query[] = {1, 1};
    int neighbor = -1;
    float distance = -1;
    flann::Matrix<float> queries(query, 1, 2);
    flann::Matrix<int> neighbors(&neighbor, 1, 1);
    flann::Matrix<float> distances(&distance, 1, 1);
    if (cpp_index.knnSearch(queries, neighbors, distances, 1, flann::SearchParams(-1)) != 1
        || neighbor != 1 || distance != 0)
        return 8;

    if (!check_runtime("flann", reinterpret_cast<const void *>(&flann_build_index_float), AUTOLIB_EXPECT_FLANN_ROOT))
        return 5;
#endif
#ifdef AUTOLIB_TEST_ZLMEDIAKIT
    if (mk_webrtc_close_session(nullptr, nullptr) != 1)
        return 1;
#endif
#if defined(AUTOLIB_TEST_LIBSRTP) && !defined(AUTOLIB_TEST_ZLMEDIAKIT)
    if (srtp_init() != srtp_err_status_ok || srtp_shutdown() != srtp_err_status_ok)
        return 1;
#endif
    return 0;
}
#endif
