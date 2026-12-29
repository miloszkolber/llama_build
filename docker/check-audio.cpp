#include <cmath>
#include <fstream>
#include <iterator>
#include <vector>

// Use the multipart server's memory overload, not the file/FFmpeg path.
bool read_audio_data(const char *, size_t, std::vector<float> &,
                     std::vector<std::vector<float>> &, bool);

int main(int argc, char **argv) {
    if (argc != 3) return 1;
    for (int i = 1; i < argc; ++i) {
        std::ifstream file(argv[i], std::ios::binary);
        std::vector<char> bytes(std::istreambuf_iterator<char>{file}, {});
        std::vector<float> pcm;
        std::vector<std::vector<float>> channels;
        if (bytes.empty() || !read_audio_data(bytes.data(), bytes.size(), pcm, channels, false))
            return 1;
        double energy = 0;
        for (double sample : pcm) energy += sample * sample;
        if (pcm.size() < 160000 || pcm.size() > 192000 ||
            !std::isfinite(energy) || energy / pcm.size() < 0.001) return 1;
    }
}
