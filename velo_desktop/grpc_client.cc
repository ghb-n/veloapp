#include "grpc_client.h"

namespace velo {

GrpcClient::GrpcClient(const std::string& address) {
  channel_ = grpc::CreateChannel(address, grpc::InsecureChannelCredentials());
  auth_stub_ = auth::AuthService::NewStub(channel_);
  chat_stub_ = chat::ChatService::NewStub(channel_);
}

bool GrpcClient::Login(const std::string& email, const std::string& password,
                       std::string& token_out, std::int64_t& user_id_out,
                       std::string& error_out) {
  auth::LoginRequest request;
  request.set_email(email);
  request.set_password(password);
  auth::LoginResponse response;
  auto status = WithAuth([&](grpc::ClientContext& ctx) {
    return auth_stub_->Login(&ctx, request, &response);
  });
  if (!status.ok()) {
    error_out = status.error_message();
    return false;
  }
  token_out = response.token();
  user_id_out = response.user_id();
  return true;
}

bool GrpcClient::Register(const std::string& name, const std::string& username,
                          const std::string& email, const std::string& password,
                          std::string& message_out, std::string& error_out) {
  auth::RegisterRequest request;
  request.set_name(name);
  request.set_username(username);
  request.set_email(email);
  request.set_password(password);
  auth::RegisterResponse response;
  auto status = WithAuth([&](grpc::ClientContext& ctx) {
    return auth_stub_->Register(&ctx, request, &response);
  });
  if (!status.ok()) {
    error_out = status.error_message();
    return false;
  }
  message_out = response.msg();
  return true;
}

bool GrpcClient::ListRoomMembers(std::int64_t room_id,
                                 std::vector<MemberInfo>& members_out,
                                 std::string& error_out) {
  chat::GetRoomMembersRequest request;
  request.set_room_id(room_id);
  chat::GetRoomMembersResponse response;
  auto status = WithAuth([&](grpc::ClientContext& ctx) {
    return chat_stub_->GetRoomMembers(&ctx, request, &response);
  });
  if (!status.ok()) {
    error_out = status.error_message();
    return false;
  }
  members_out.clear();
  for (const auto& m : response.members()) {
    MemberInfo info;
    info.user_id = m.user_id();
    info.username = m.username();
    info.name = m.name();
    info.role = m.role();
    members_out.push_back(std::move(info));
  }
  return true;
}

bool GrpcClient::ListRooms(std::vector<RoomInfo>& rooms_out, std::string& error_out) {
  chat::ListRoomsRequest request;
  chat::ListRoomsResponse response;
  auto status = WithAuth([&](grpc::ClientContext& ctx) {
    return chat_stub_->ListRooms(&ctx, request, &response);
  });
  if (!status.ok()) {
    error_out = status.error_message();
    return false;
  }
  rooms_out.clear();
  for (const auto& r : response.rooms()) {
    RoomInfo info;
    info.chat_id = r.chat_id();
    info.owner_id = r.owner_id();
    info.room_type = r.room_type();
    info.room_privacy = r.room_privacy();
    info.room_name = r.room_name();
    info.room_desc = r.room_desc();
    info.created_at = r.created_at();
    info.member_count = r.member_count();
    rooms_out.push_back(std::move(info));
  }
  return true;
}

bool GrpcClient::CreateRoom(const std::string& room_type,
                            const std::string& room_privacy,
                            const std::string& name,
                            const std::string& description,
                            const std::vector<std::int64_t>& member_ids,
                            std::int64_t& room_id_out, std::string& error_out) {
  chat::CreateRoomRequest request;
  request.set_room_type(room_type);
  request.set_room_privacy(room_privacy);
  request.set_room_name(name);
  request.set_room_desc(description);
  for (auto id : member_ids) {
    request.add_member_ids(id);
  }
  chat::CreateRoomResponse response;
  auto status = WithAuth([&](grpc::ClientContext& ctx) {
    return chat_stub_->CreateRoom(&ctx, request, &response);
  });
  if (!status.ok()) {
    error_out = status.error_message();
    return false;
  }
  room_id_out = response.room_id();
  return true;
}

bool GrpcClient::SendMessage(std::int64_t room_id, const std::string& content,
                             std::string& error_out) {
  chat::SendMessageRequest request;
  request.set_room_id(room_id);
  request.set_content(content);
  chat::SendMessageResponse response;
  auto status = WithAuth([&](grpc::ClientContext& ctx) {
    return chat_stub_->SendMessage(&ctx, request, &response);
  });
  if (!status.ok()) {
    error_out = status.error_message();
    return false;
  }
  return true;
}

bool GrpcClient::GetMessages(std::int64_t room_id, std::int32_t limit,
                             std::vector<MessageInfo>& messages_out,
                             std::string& error_out) {
  chat::GetMessagesRequest request;
  request.set_room_id(room_id);
  request.set_limit(limit);
  chat::GetMessagesResponse response;
  auto status = WithAuth([&](grpc::ClientContext& ctx) {
    return chat_stub_->GetMessages(&ctx, request, &response);
  });
  if (!status.ok()) {
    error_out = status.error_message();
    return false;
  }
  messages_out.clear();
  for (const auto& m : response.messages()) {
    MessageInfo info;
    info.message_id = m.message_id();
    info.sender_id = m.sender_id();
    info.content = m.content();
    info.created_at = m.created_at();
    messages_out.push_back(std::move(info));
  }
  return true;
}

}  // namespace velo
