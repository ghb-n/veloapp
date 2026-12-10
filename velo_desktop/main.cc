// Velo desktop smoke client.
// Usage:
//   ./VeloApp <email> <password>                 create account is NOT attempted; logs in
//   ./VeloApp --register <name> <username> <email> <password>
//
// Reads the server address from VELO_SERVER (default: localhost:50051).

#include <grpcpp/client_context.h>
#include <grpcpp/grpcpp.h>

#include <cstdlib>
#include <iostream>
#include <memory>
#include <string>

#include "auth.grpc.pb.h"
#include "auth.pb.h"

using grpc::Channel;
using grpc::ClientContext;
using grpc::Status;
using auth::AuthService;
using auth::LoginRequest;
using auth::LoginResponse;
using auth::RegisterRequest;
using auth::RegisterResponse;

namespace {

std::string ServerAddress() {
  const char* env = std::getenv("VELO_SERVER");
  return (env && *env) ? std::string(env) : "localhost:50051";
}

class AuthClient {
 public:
  explicit AuthClient(std::shared_ptr<Channel> channel)
      : stub_(AuthService::NewStub(std::move(channel))) {}

  bool Login(const std::string& email, const std::string& password) {
    LoginRequest request;
    request.set_email(email);
    request.set_password(password);

    LoginResponse reply;
    ClientContext context;
    Status status = stub_->Login(&context, request, &reply);

    if (status.ok()) {
      std::cout << "Login success | user_id: " << reply.user_id() << "\n"
                << "Token: " << reply.token() << std::endl;
      return true;
    }
    std::cerr << "Login failed (" << static_cast<int>(status.error_code())
              << "): " << status.error_message() << std::endl;
    return false;
  }

  bool Register(const std::string& name, const std::string& username,
                const std::string& email, const std::string& password) {
    RegisterRequest request;
    request.set_name(name);
    request.set_username(username);
    request.set_email(email);
    request.set_password(password);

    RegisterResponse reply;
    ClientContext context;
    Status status = stub_->Register(&context, request, &reply);

    if (status.ok()) {
      std::cout << "Register success: " << reply.msg() << std::endl;
      return true;
    }
    std::cerr << "Register failed (" << static_cast<int>(status.error_code())
              << "): " << status.error_message() << std::endl;
    return false;
  }

 private:
  std::unique_ptr<AuthService::Stub> stub_;
};

void PrintUsage(const char* prog) {
  std::cerr << "Usage:\n"
            << "  " << prog << " <email> <password>\n"
            << "  " << prog
            << " --register <name> <username> <email> <password>\n"
            << "Server address via VELO_SERVER env var (default localhost:50051).\n";
}

}  // namespace

int main(int argc, char** argv) {
  AuthClient client(grpc::CreateChannel(ServerAddress(),
                                        grpc::InsecureChannelCredentials()));

  std::string cmd(argv[1] ? argv[1] : "");
  if (cmd == "--register") {
    if (argc != 6) {
      PrintUsage(argv[0]);
      return 2;
    }
    return client.Register(argv[2], argv[3], argv[4], argv[5]) ? 0 : 1;
  }

  if (argc != 3) {
    PrintUsage(argv[0]);
    return 2;
  }
  return client.Login(argv[1], argv[2]) ? 0 : 1;
}
