#include <atomic>
#include <chrono>
#include <iostream>
#include <thread>
#include <cstdint>

constexpr std::uint64_t ITERATIONS = 50'000'000;

struct AdjacentCounters {
    std::atomic<std::uint64_t> counters[2]{};
};

struct alignas(64) PaddedCounter {
    std::atomic<std::uint64_t> value{0};
};

struct PaddedCounters {
    PaddedCounter counters[2];
};

template <typename Counters>
double run(Counters& counters) {
    auto start = std::chrono::steady_clock::now();

    std::thread t1([&] {
        for (std::uint64_t i = 0; i < ITERATIONS; ++i) {
            counters.counters[0].value++;
        }
    });

    std::thread t2([&] {
        for (std::uint64_t i = 0; i < ITERATIONS; ++i) {
            counters.counters[1].value++;
        }
    });

    t1.join();
    t2.join();

    auto end = std::chrono::steady_clock::now();

    return std::chrono::duration<double, std::milli>(end - start).count();
}

// Отдельная функция для варианта A
double runAdjacent(AdjacentCounters& counters) {
    auto start = std::chrono::steady_clock::now();

    std::thread t1([&] {
        for (std::uint64_t i = 0; i < ITERATIONS; ++i) {
            counters.counters[0].fetch_add(1, std::memory_order_relaxed);
        }
    });

    std::thread t2([&] {
        for (std::uint64_t i = 0; i < ITERATIONS; ++i) {
            counters.counters[1].fetch_add(1, std::memory_order_relaxed);
        }
    });

    t1.join();
    t2.join();

    auto end = std::chrono::steady_clock::now();

    return std::chrono::duration<double, std::milli>(end - start).count();
}

// Вариант B
double runPadded(PaddedCounters& counters) {
    auto start = std::chrono::steady_clock::now();

    std::thread t1([&] {
        for (std::uint64_t i = 0; i < ITERATIONS; ++i) {
            counters.counters[0].value.fetch_add(1, std::memory_order_relaxed);
        }
    });

    std::thread t2([&] {
        for (std::uint64_t i = 0; i < ITERATIONS; ++i) {
            counters.counters[1].value.fetch_add(1, std::memory_order_relaxed);
        }
    });

    t1.join();
    t2.join();

    auto end = std::chrono::steady_clock::now();

    return std::chrono::duration<double, std::milli>(end - start).count();
}

int main() {
    AdjacentCounters adjacent;
    PaddedCounters padded;

    double timeA = runAdjacent(adjacent);
    double timeB = runPadded(padded);

    std::cout << "Variant A (adjacent): " << timeA << " ms\n";
    std::cout << "Variant B (padded): " << timeB << " ms\n";
    std::cout << "Speedup: " << timeA / timeB << "x\n";

    std::cout << "Counters A: "
              << adjacent.counters[0] << " "
              << adjacent.counters[1] << '\n';

    std::cout << "Counters B: "
              << padded.counters[0].value << " "
              << padded.counters[1].value << '\n';
}