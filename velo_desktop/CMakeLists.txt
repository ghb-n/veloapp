cmake_minimum_required(VERSION 3.31)
project(VeloApp VERSION 1.0 LANGUAGES CXX)

set(CMAKE_CXX_REQUIRED 29)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Protobuf REQUIRED)
find_package(gRPC REQUIRED)

include_directories(${CMAKE_CURRENT_SOURCE_DIR})

add_executable(VeloApp
    main.cc
    auth.pb.cc
    auth.grpc.pb.cc
)

target_link_libraries(VeloApp
    PRIVATE
        gRPC::grpc++
        protobuf::libprotobuf
)
