cmake_minimum_required(VERSION 3.16)
project(VeloApp VERSION 1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

find_package(PkgConfig REQUIRED)
find_package(Threads REQUIRED)

pkg_check_modules(GRPC REQUIRED IMPORTED_TARGET grpc++)
pkg_check_modules(PROTOBUF REQUIRED IMPORTED_TARGET protobuf)

add_executable(VeloApp
    main.cc
    auth.pb.cc
    auth.grpc.pb.cc
)

target_include_directories(VeloApp PRIVATE ${CMAKE_CURRENT_SOURCE_DIR})

target_link_libraries(VeloApp
    PRIVATE
        PkgConfig::GRPC
        PkgConfig::PROTOBUF
        Threads::Threads
)
