#include <cstddef>
#include <iostream>

struct Mixed {
    char a;
    int b;
    char c;
    double d;
    short e;
};

#pragma pack(push, 1)
struct PackedMixed {
    char a;
    int b;
    char c;
    double d;
    short e;
};
#pragma pack(pop)

int main() {
    std::cout << "Regular Mixed\n";
    std::cout << "Size: " << sizeof(Mixed) << '\n';
    std::cout << "Alignment: " << alignof(Mixed) << '\n';
    std::cout << "a: " << offsetof(Mixed, a) << '\n';
    std::cout << "b: " << offsetof(Mixed, b) << '\n';
    std::cout << "c: " << offsetof(Mixed, c) << '\n';
    std::cout << "d: " << offsetof(Mixed, d) << '\n';
    std::cout << "e: " << offsetof(Mixed, e) << "\n\n";

    std::cout << "Packed Mixed\n";
    std::cout << "Size: " << sizeof(PackedMixed) << '\n';
    std::cout << "Alignment: " << alignof(PackedMixed) << '\n';
    std::cout << "a: " << offsetof(PackedMixed, a) << '\n';
    std::cout << "b: " << offsetof(PackedMixed, b) << '\n';
    std::cout << "c: " << offsetof(PackedMixed, c) << '\n';
    std::cout << "d: " << offsetof(PackedMixed, d) << '\n';
    std::cout << "e: " << offsetof(PackedMixed, e) << '\n';

    PackedMixed value{};
    std::cout << "\nPacked field address\n";
    std::cout << "Address of b: "
              << static_cast<void*>(&value.b) << '\n';

    return 0;
}