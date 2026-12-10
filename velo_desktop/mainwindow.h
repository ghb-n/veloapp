#pragma once

#include <QMainWindow>
#include <QDialog>
#include <QTimer>

#include <cstdint>
#include <memory>
#include <unordered_map>
#include <vector>

#include "grpc_client.h"

class QComboBox;
class QLabel;
class QLineEdit;
class QListWidget;
class QPushButton;
class QScrollArea;
class QStackedWidget;
class QVBoxLayout;
class QWidget;

class NewRoomDialog : public QDialog {
  Q_OBJECT

 public:
  explicit NewRoomDialog(QWidget* parent = nullptr);

  std::string RoomName() const;
  std::string Description() const;
  std::string RoomType() const;
  std::string Privacy() const;
  std::vector<std::int64_t> MemberIds() const;

 private:
  QLineEdit* name_edit_ = nullptr;
  QLineEdit* desc_edit_ = nullptr;
  QComboBox* type_combo_ = nullptr;
  QComboBox* privacy_combo_ = nullptr;
  QLineEdit* members_edit_ = nullptr;
};

class MainWindow : public QMainWindow {
  Q_OBJECT

 public:
  explicit MainWindow(QWidget* parent = nullptr);

  bool PerformLogin(const std::string& email, const std::string& password);
  bool SelectRoomById(std::int64_t room_id);

 private slots:
  void HandleLogin();
  void HandleRegister();
  void HandleLogout();
  void HandleNewRoom();
  void HandleRoomSelected();
  void HandleSend();
  void RefreshCurrentRoom();

 private:
  void BuildAuthPage();
  void BuildChatPage();
  void RefreshRoomList();
  void RefreshMembers();
  void ClearMessages();
  void AppendMessage(const velo::MessageInfo& message);
  QString DisplayNameFor(std::int64_t user_id) const;
  QString RoleFor(std::int64_t user_id) const;
  void ShowAuthStatus(const QString& message, bool is_error);

  velo::GrpcClient client_;
  std::int64_t user_id_ = 0;
  std::string user_email_;
  std::int64_t current_room_id_ = 0;
  std::int64_t last_message_id_ = 0;
  std::vector<velo::RoomInfo> rooms_;
  std::unordered_map<std::int64_t, velo::MemberInfo> members_;

  QStackedWidget* pages_ = nullptr;

  QLineEdit* login_email_ = nullptr;
  QLineEdit* login_password_ = nullptr;
  QLineEdit* register_name_ = nullptr;
  QLineEdit* register_username_ = nullptr;
  QLineEdit* register_email_ = nullptr;
  QLineEdit* register_password_ = nullptr;
  QLabel* auth_status_ = nullptr;

  QLabel* user_email_label_ = nullptr;
  QLabel* room_title_label_ = nullptr;
  QLabel* room_meta_label_ = nullptr;
  QLabel* chat_status_ = nullptr;
  QListWidget* room_list_ = nullptr;
  QScrollArea* messages_scroll_ = nullptr;
  QWidget* messages_container_ = nullptr;
  QVBoxLayout* messages_layout_ = nullptr;
  QLineEdit* message_input_ = nullptr;
  QPushButton* send_button_ = nullptr;

  QTimer poll_timer_;
};
