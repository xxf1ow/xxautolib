#include <mk_mediakit.h>

#ifdef _WIN32
#include <filesystem>
#include <windows.h>
#endif

int main(int argc, char **argv) {
#ifdef _WIN32
    wchar_t loaded[MAX_PATH];
    const auto module = GetModuleHandleW(L"mk_api.dll");
    const auto length = module ? GetModuleFileNameW(module, loaded, MAX_PATH) : 0;
    if (argc != 2 || length == 0 || length == MAX_PATH)
        return 2;
    if (!std::filesystem::equivalent(loaded, argv[1]))
        return 3;
#endif
    return mk_webrtc_close_session(nullptr, nullptr) == 1 ? 0 : 1;
}
