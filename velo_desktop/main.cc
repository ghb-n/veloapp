#include <grpcpp/client_context.h>
#include <iostream>
#include <memory>
#include <string>

#include <grpcpp/grpcpp.h>
#include "auth.pb.h"
#include "auth.grpc.pb.h"

using grpc::Channel;
using grpc::ClientContext;
using grpc::Status;
using auth::AuthService;
using auth::LoginRequest;
using auth::LoginResponse;
using auth::RegisterRequest;
using auth::RegisterResponse;

class AuthClient {
 public:
  AuthClient(std::shared_ptr<Channel> channel)
      : stub_(AuthService::NewStub(channel)) {}

  bool Login(const std::string& email, const std::string& password) {
    LoginRequest request;
    request.set_email(email);
    request.set_password(password);

    LoginResponse reply;
    ClientContext context;

    Status status = stub_->Login(&context, request, &reply);

    if (status.ok()) {
      std::cout << "Login Success! Token: " << reply.token()
                << " | User ID: " << reply.user_id() << std::endl;
      return true;
    } else {
      std::cout << "RPC failed: " << status.error_message() << std::endl;
      return false;
    }
  }

  bool Register(const std::string& name, const std::string& username, const std::string& email, const std::string& password) {
      RegisterRequest request;
      request.set_name(name);
      request.set_username(username);
      request.set_email(email);
      request.set_password(password);

      RegisterResponse reply;
      ClientContext context;

      Status status = stub_->Register(&context, request, &reply);

      if (status.ok()) {
          std::cout << "Register Success! Message: " << reply.msg() << std::endl;
          return true;
      } else {
          std::cout << "RPC Failed: " << status.error_message() << std::endl;
          return false;
      }
  }

 private:
  std::unique_ptr<AuthService::Stub> stub_;
};

int main(int argc, char** argv) {
  // Connect to the Go gRPC server running locally on port 50051
  std::string target_str = "localhost:50051";
  AuthClient client(
      grpc::CreateChannel(target_str, grpc::InsecureChannelCredentials()));

  std::cout << "Attempting to log in via gRPC..." << std::endl;
  client.Register("Ivan", "ivanivanov", "ivan@velo.app", "minecraft123");

  return 0;
}
