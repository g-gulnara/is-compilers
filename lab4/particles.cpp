#include <algorithm>
#include <chrono>
#include <cstddef>
#include <iostream>
#include <vector>

constexpr std::size_t kParticleCount = 10'000'000;
constexpr int kRuns = 5;

struct Particle {
    float x;
    float y;
    float z;
    float vx;
    float vy;
    float vz;
    int color;
};

struct ParticlesSoA {
    std::vector<float> x;
    std::vector<float> y;
    std::vector<float> z;
    std::vector<float> vx;
    std::vector<float> vy;
    std::vector<float> vz;
    std::vector<int> color;

    explicit ParticlesSoA(std::size_t size)
        : x(size, 1.0f),
          y(size, 1.0f),
          z(size, 1.0f),
          vx(size, 0.5f),
          vy(size, 0.5f),
          vz(size, 0.5f),
          color(size, 0) {}
};

template <typename Function>
double MeasureMedian(Function function) {
    std::vector<double> times;
    times.reserve(kRuns);

    for (int run = 0; run < kRuns; ++run) {
        auto start = std::chrono::steady_clock::now();

        function();

        auto end = std::chrono::steady_clock::now();

        double elapsed =
            std::chrono::duration<double, std::milli>(end - start).count();

        times.push_back(elapsed);
    }

    std::sort(times.begin(), times.end());
    return times[times.size() / 2];
}

int main() {
    std::vector<Particle> aos(kParticleCount);

    for (auto& particle : aos) {
        particle.x = 1.0f;
        particle.y = 1.0f;
        particle.z = 1.0f;
        particle.vx = 0.5f;
        particle.vy = 0.5f;
        particle.vz = 0.5f;
        particle.color = 0;
    }

    ParticlesSoA soa(kParticleCount);

    auto updateAos = [&]() {
        for (auto& particle : aos) {
            particle.x += particle.vx;
            particle.y += particle.vy;
            particle.z += particle.vz;
        }
    };

    auto updateSoA = [&]() {
        for (std::size_t i = 0; i < kParticleCount; ++i) {
            soa.x[i] += soa.vx[i];
            soa.y[i] += soa.vy[i];
            soa.z[i] += soa.vz[i];
        }
    };

    double aosTime = MeasureMedian(updateAos);
    double soaTime = MeasureMedian(updateSoA);

    std::cout << "AoS median: " << aosTime << " ms\n";
    std::cout << "SoA median: " << soaTime << " ms\n";
    std::cout << "Speedup: " << aosTime / soaTime << "x\n";

    std::cout << "Check: "
              << aos[0].x << " "
              << soa.x[0] << '\n';

    return 0;
}