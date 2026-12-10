#pragma once

#include <grpcpp/grpcpp.h>

#include <algorithm>
#include <cstdint>
#include <memory>
#include <string>
#include <vector>

#include "auth.grpc.pb.h"
#include "chat.grpc.pb.h"

namespace velo {

struct RoomInfo {
  std::int64_t chat_id = 0;
  std::int64_t owner_id = 0;
  std::string room_type;
  std::string room_privacy;
  std::string room_name;
  std::string room_desc;
  std::int64_t created_at = 0;
  std::int32_t member_count = 0;
};

struct MemberInfo {
  std::int64_t user_id = 0;
  std::string username;
  std::string name;
  std::string role;
};

struct MessageInfo {
  std::int64_t message_id = 0;
  std::int64_t sender_id = 0;
  std::string content;
  std::int64_t created_at = 0;
};

class GrpcClient {
 public:
  explicit GrpcClient(const std::string& address);

  bool Login(const std::string& email, const std::string& password,
             std::string& token_out, std::int64_t& user_id_out,
             std::string& error_out);
  bool Register(const std::string& name, const std::string& username,
                const std::string& email, const std::string& password,
                std::string& message_out, std::string& error_out);

  ~GrpcClient() { ClearToken(); }
  // Tokens live in memory only (never written to disk). Overwriting before
  // replacing/clearing limits how long stale bytes linger in the heap.
  void SetToken(const std::string& token) {
    std::fill(token_.begin(), token_.end(), '\0');
    token_ = token;
  }
  void ClearToken() {
    std::fill(token_.begin(), token_.end(), '\0');
    token_.clear();
    token_.shrink_to_fit();
  }
  bool HasToken() const { return !token_.empty(); }

  bool ListRoomMembers(std::int64_t room_id, std::vector<MemberInfo>& members_out,
                       std::string& error_out);
  bool ListRooms(std::vector<RoomInfo>& rooms_out, std::string& error_out);
  bool CreateRoom(const std::string& room_type, const std::string& room_privacy,
                  const std::string& name, const std::string& description,
                  const std::vector<std::int64_t>& member_ids,
                  std::int64_t& room_id_out, std::string& error_out);
  bool SendMessage(std::int64_t room_id, const std::string& content,
                   std::string& error_out);
  bool GetMessages(std::int64_t room_id, std::int32_t limit,
                   std::vector<MessageInfo>& messages_out, std::string& error_out);

 private:
  template <typename F>
  auto WithAuth(F&& fn) const -> decltype(fn(std::declval<grpc::ClientContext&>())) {
    grpc::ClientContext ctx;
    ctx.set_deadline(std::chrono::system_clock::now() + std::chrono::seconds(10));
    if (!token_.empty()) {
      ctx.AddMetadata("authorization", "Bearer " + token_);
    }
    return fn(ctx);
  }

  std::shared_ptr<grpc::Channel> channel_;
  std::unique_ptr<auth::AuthService::Stub> auth_stub_;
  std::unique_ptr<chat::ChatService::Stub> chat_stub_;
  std::string token_;
};

}  // namespace velo
