#include "mainwindow.h"

#include "theme.h"

#include <QComboBox>
#include <QDateTime>
#include <QDialogButtonBox>
#include <QFormLayout>
#include <QFrame>
#include <QHBoxLayout>
#include <QLabel>
#include <QLineEdit>
#include <QListWidget>
#include <QPushButton>
#include <QRegularExpression>
#include <QScrollArea>
#include <QScrollBar>
#include <QStackedWidget>
#include <QStyle>
#include <QTabWidget>
#include <QTimer>
#include <QVBoxLayout>
#include <QWidget>

NewRoomDialog::NewRoomDialog(QWidget* parent) : QDialog(parent) {
  setWindowTitle("New Room");
  auto* form = new QFormLayout(this);
  form->setContentsMargins(20, 20, 20, 20);
  form->setSpacing(12);

  name_edit_ = new QLineEdit(this);
  name_edit_->setMaxLength(30);
  form->addRow("Name:", name_edit_);

  type_combo_ = new QComboBox(this);
  type_combo_->addItems({"group", "private"});
  form->addRow("Type:", type_combo_);

  privacy_combo_ = new QComboBox(this);
  privacy_combo_->addItems({"private", "public"});
  form->addRow("Privacy:", privacy_combo_);

  desc_edit_ = new QLineEdit(this);
  desc_edit_->setMaxLength(2000);
  form->addRow("Description:", desc_edit_);

  members_edit_ = new QLineEdit(this);
  members_edit_->setPlaceholderText("comma-separated user IDs to add");
  form->addRow("Members:", members_edit_);

  auto* button_box = new QDialogButtonBox(QDialogButtonBox::Ok | QDialogButtonBox::Cancel, this);
  if (auto* ok_button = button_box->button(QDialogButtonBox::Ok)) {
    ok_button->setObjectName("primaryButton");
    ok_button->setText("Create room");
  }
  if (auto* cancel_button = button_box->button(QDialogButtonBox::Cancel)) {
    cancel_button->setObjectName("ghostButton");
  }
  connect(button_box, &QDialogButtonBox::accepted, this, &QDialog::accept);
  connect(button_box, &QDialogButtonBox::rejected, this, &QDialog::reject);
  form->addRow(button_box);
}

std::string NewRoomDialog::RoomName() const {
  return name_edit_->text().trimmed().toStdString();
}

std::string NewRoomDialog::Description() const {
  return desc_edit_->text().trimmed().toStdString();
}

std::string NewRoomDialog::RoomType() const {
  return type_combo_->currentText().toStdString();
}

std::string NewRoomDialog::Privacy() const {
  return privacy_combo_->currentText().toStdString();
}

std::vector<std::int64_t> NewRoomDialog::MemberIds() const {
  std::vector<std::int64_t> ids;
  const QStringList parts = members_edit_->text().split(QRegularExpression("[,\\s]+"), Qt::SkipEmptyParts);
  for (const QString& part : parts) {
    bool ok = false;
    const qint64 id = part.toLongLong(&ok);
    if (ok && id > 0) {
      ids.push_back(static_cast<std::int64_t>(id));
    }
  }
  return ids;
}

MainWindow::MainWindow(QWidget* parent) : QMainWindow(parent), client_([] {
    const char* env = qgetenv("VELO_SERVER").constData();
    return std::string(env && *env ? env : "localhost:50051");
  }()) {
  setWindowTitle("Velo");
  resize(1000, 640);
  setStyleSheet(kAppStyle);

  pages_ = new QStackedWidget(this);
  setCentralWidget(pages_);

  BuildAuthPage();
  BuildChatPage();

  connect(&poll_timer_, &QTimer::timeout, this, &MainWindow::RefreshCurrentRoom);
}

void MainWindow::BuildAuthPage() {
  auto* page = new QWidget(this);
  auto* page_layout = new QVBoxLayout(page);
  page_layout->setContentsMargins(32, 32, 32, 32);

  auto* card = new QFrame(page);
  card->setObjectName("authCard");
  card->setFixedWidth(420);
  auto* card_layout = new QVBoxLayout(card);
  card_layout->setContentsMargins(28, 28, 28, 24);
  card_layout->setSpacing(12);

  auto* brand = new QLabel("Velo", card);
  brand->setObjectName("brandTitle");
  brand->setAlignment(Qt::AlignCenter);
  card_layout->addWidget(brand);

  auto* tagline = new QLabel("Real-time messaging", card);
  tagline->setObjectName("brandTag");
  tagline->setAlignment(Qt::AlignCenter);
  card_layout->addWidget(tagline);
  card_layout->addSpacing(8);

  auto* tabs = new QTabWidget(card);
  tabs->setDocumentMode(true);

  auto* login_tab = new QWidget(tabs);
  login_tab->setObjectName("authPage");
  auto* login_form = new QFormLayout(login_tab);
  login_form->setContentsMargins(0, 16, 0, 0);
  login_form->setSpacing(12);
  login_email_ = new QLineEdit(login_tab);
  login_email_->setPlaceholderText("you@example.com");
  login_password_ = new QLineEdit(login_tab);
  login_password_->setEchoMode(QLineEdit::Password);
  login_password_->setPlaceholderText("Your password");
  login_form->addRow("Email:", login_email_);
  login_form->addRow("Password:", login_password_);
  auto* login_button = new QPushButton("Log in", login_tab);
  login_button->setObjectName("primaryButton");
  login_form->addRow(login_button);
  connect(login_button, &QPushButton::clicked, this, &MainWindow::HandleLogin);
  connect(login_password_, &QLineEdit::returnPressed, this, &MainWindow::HandleLogin);
  tabs->addTab(login_tab, "Login");

  auto* register_tab = new QWidget(tabs);
  register_tab->setObjectName("authPage");
  auto* register_form = new QFormLayout(register_tab);
  register_form->setContentsMargins(0, 16, 0, 0);
  register_form->setSpacing(12);
  register_name_ = new QLineEdit(register_tab);
  register_username_ = new QLineEdit(register_tab);
  register_email_ = new QLineEdit(register_tab);
  register_email_->setPlaceholderText("you@example.com");
  register_password_ = new QLineEdit(register_tab);
  register_password_->setEchoMode(QLineEdit::Password);
  register_password_->setPlaceholderText("At least 8 characters");
  register_form->addRow("Name:", register_name_);
  register_form->addRow("Username:", register_username_);
  register_form->addRow("Email:", register_email_);
  register_form->addRow("Password:", register_password_);
  auto* register_button = new QPushButton("Create account", register_tab);
  register_button->setObjectName("primaryButton");
  register_form->addRow(register_button);
  connect(register_button, &QPushButton::clicked, this, &MainWindow::HandleRegister);
  connect(register_password_, &QLineEdit::returnPressed, this, &MainWindow::HandleRegister);
  tabs->addTab(register_tab, "Register");

  card_layout->addWidget(tabs);

  auth_status_ = new QLabel(card);
  auth_status_->setWordWrap(true);
  auth_status_->setAlignment(Qt::AlignCenter);
  auth_status_->setMinimumHeight(18);
  card_layout->addWidget(auth_status_);

  page_layout->addStretch(1);
  page_layout->addWidget(card, 0, Qt::AlignHCenter);
  page_layout->addStretch(1);

  pages_->addWidget(page);
}

void MainWindow::BuildChatPage() {
  auto* page = new QWidget(this);
  auto* layout = new QHBoxLayout(page);
  layout->setContentsMargins(0, 0, 0, 0);
  layout->setSpacing(0);

  auto* sidebar = new QWidget(page);
  sidebar->setObjectName("sidebar");
  sidebar->setFixedWidth(280);
  auto* sidebar_layout = new QVBoxLayout(sidebar);
  sidebar_layout->setContentsMargins(12, 16, 12, 12);
  sidebar_layout->setSpacing(8);

  auto* brand = new QLabel("Velo", sidebar);
  brand->setObjectName("roomTitle");
  sidebar_layout->addWidget(brand);

  user_email_label_ = new QLabel("Not signed in", sidebar);
  user_email_label_->setObjectName("userName");
  user_email_label_->setTextFormat(Qt::PlainText);
  user_email_label_->setWordWrap(true);
  sidebar_layout->addWidget(user_email_label_);
  sidebar_layout->addSpacing(8);

  auto* rooms_label = new QLabel("ROOMS", sidebar);
  rooms_label->setObjectName("sectionLabel");
  sidebar_layout->addWidget(rooms_label);

  auto* new_room_button = new QPushButton("+ New Room", sidebar);
  new_room_button->setObjectName("newRoomButton");
  connect(new_room_button, &QPushButton::clicked, this, &MainWindow::HandleNewRoom);
  sidebar_layout->addWidget(new_room_button);

  room_list_ = new QListWidget(sidebar);
  room_list_->setObjectName("roomList");
  connect(room_list_, &QListWidget::currentRowChanged, this, [this](int) { HandleRoomSelected(); });
  sidebar_layout->addWidget(room_list_, 1);

  auto* logout_button = new QPushButton("Log out", sidebar);
  logout_button->setObjectName("ghostButton");
  connect(logout_button, &QPushButton::clicked, this, &MainWindow::HandleLogout);
  sidebar_layout->addWidget(logout_button);

  layout->addWidget(sidebar);

  auto* chat_panel = new QWidget(page);
  auto* chat_layout = new QVBoxLayout(chat_panel);
  chat_layout->setContentsMargins(0, 0, 0, 0);
  chat_layout->setSpacing(0);

  auto* header = new QWidget(chat_panel);
  header->setObjectName("chatHeader");
  auto* header_layout = new QVBoxLayout(header);
  header_layout->setContentsMargins(18, 10, 18, 10);
  header_layout->setSpacing(2);
  room_title_label_ = new QLabel("Select a room", header);
  room_title_label_->setObjectName("roomTitle");
  room_title_label_->setTextFormat(Qt::PlainText);
  header_layout->addWidget(room_title_label_);
  room_meta_label_ = new QLabel("Choose a room to start chatting", header);
  room_meta_label_->setObjectName("roomMeta");
  header_layout->addWidget(room_meta_label_);
  chat_layout->addWidget(header);

  messages_scroll_ = new QScrollArea(chat_panel);
  messages_scroll_->setObjectName("messagesArea");
  messages_scroll_->setWidgetResizable(true);
  messages_scroll_->setFrameShape(QFrame::NoFrame);
  messages_scroll_->setHorizontalScrollBarPolicy(Qt::ScrollBarAlwaysOff);
  messages_scroll_->viewport()->setStyleSheet("background: #313338;");
  messages_container_ = new QWidget(messages_scroll_);
  messages_container_->setObjectName("messagesContainer");
  messages_container_->setAttribute(Qt::WA_StyledBackground, true);
  messages_container_->setObjectName("messagesContainer");
  messages_layout_ = new QVBoxLayout(messages_container_);
  messages_layout_->setContentsMargins(18, 16, 18, 16);
  messages_layout_->setSpacing(14);
  messages_layout_->addStretch(1);
  messages_scroll_->setWidget(messages_container_);
  chat_layout->addWidget(messages_scroll_, 1);

  auto* input_bar = new QWidget(chat_panel);
  input_bar->setObjectName("inputBar");
  auto* input_layout = new QHBoxLayout(input_bar);
  input_layout->setContentsMargins(16, 12, 16, 12);
  input_layout->setSpacing(10);
  message_input_ = new QLineEdit(input_bar);
  message_input_->setObjectName("messageInput");
  message_input_->setPlaceholderText("Type a message...");
  message_input_->setMaxLength(4000);
  message_input_->setEnabled(false);
  send_button_ = new QPushButton("Send", input_bar);
  send_button_->setObjectName("sendButton");
  send_button_->setEnabled(false);
  connect(send_button_, &QPushButton::clicked, this, &MainWindow::HandleSend);
  connect(message_input_, &QLineEdit::returnPressed, this, &MainWindow::HandleSend);
  input_layout->addWidget(message_input_, 1);
  input_layout->addWidget(send_button_);
  chat_layout->addWidget(input_bar);

  chat_status_ = new QLabel(chat_panel);
  chat_status_->setContentsMargins(18, 0, 18, 6);
  chat_status_->setStyleSheet("color: #949ba4; font-size: 9pt; background: transparent;");
  chat_status_->setWordWrap(true);
  chat_layout->addWidget(chat_status_);

  layout->addWidget(chat_panel, 1);
  pages_->addWidget(page);
}

void MainWindow::ShowAuthStatus(const QString& message, bool is_error) {
  auth_status_->setObjectName(is_error ? "errorLabel" : "okLabel");
  auth_status_->setText(message);
  auth_status_->style()->unpolish(auth_status_);
  auth_status_->style()->polish(auth_status_);
}

void MainWindow::HandleLogin() {
  const std::string email = login_email_->text().trimmed().toStdString();
  const std::string password = login_password_->text().toStdString();
  if (email.empty() || password.empty()) {
    ShowAuthStatus("Enter email and password.", true);
    return;
  }
  PerformLogin(email, password);
}

bool MainWindow::PerformLogin(const std::string& email, const std::string& password) {
  std::string token, error;
  std::int64_t user_id = 0;
  if (!client_.Login(email, password, token, user_id, error)) {
    ShowAuthStatus(QString("Login failed: %1").arg(QString::fromStdString(error)), true);
    return false;
  }
  client_.SetToken(token);
  user_id_ = user_id;
  user_email_ = email;
  login_password_->clear();
  user_email_label_->setText(QString::fromStdString(user_email_));
  ShowAuthStatus("", false);

  pages_->setCurrentIndex(1);
  RefreshRoomList();
  poll_timer_.start(2000);
  return true;
}

bool MainWindow::SelectRoomById(std::int64_t room_id) {
  for (int i = 0; i < static_cast<int>(rooms_.size()); ++i) {
    if (rooms_[i].chat_id == room_id) {
      room_list_->setCurrentRow(i);
      return true;
    }
  }
  return false;
}

void MainWindow::HandleRegister() {
  const std::string name = register_name_->text().trimmed().toStdString();
  const std::string username = register_username_->text().trimmed().toStdString();
  const std::string email = register_email_->text().trimmed().toStdString();
  const std::string password = register_password_->text().toStdString();
  if (name.empty() || username.empty() || email.empty() || password.empty()) {
    ShowAuthStatus("Fill in all fields to register.", true);
    return;
  }

  std::string message, error;
  if (!client_.Register(name, username, email, password, message, error)) {
    ShowAuthStatus(QString("Registration failed: %1").arg(QString::fromStdString(error)), true);
    return;
  }

  register_password_->clear();
  login_email_->setText(QString::fromStdString(email));
  login_password_->setText(QString::fromStdString(password));
  ShowAuthStatus("Account created. Logging in...", false);
  HandleLogin();
}

void MainWindow::HandleLogout() {
  poll_timer_.stop();
  client_.SetToken("");
  user_id_ = 0;
  user_email_.clear();
  current_room_id_ = 0;
  last_message_id_ = 0;
  rooms_.clear();
  members_.clear();
  room_list_->clear();
  ClearMessages();
  message_input_->clear();
  message_input_->setEnabled(false);
  send_button_->setEnabled(false);
  chat_status_->clear();
  user_email_label_->setText("Not signed in");
  room_title_label_->setText("Select a room");
  room_meta_label_->setText("Choose a room to start chatting");
  login_password_->clear();
  ShowAuthStatus("", false);
  pages_->setCurrentIndex(0);
}

void MainWindow::HandleNewRoom() {
  NewRoomDialog dialog(this);
  if (dialog.exec() != QDialog::Accepted) {
    return;
  }
  const std::string name = dialog.RoomName();
  if (name.empty()) {
    chat_status_->setText("Room name is required.");
    return;
  }

  std::string error;
  std::int64_t room_id = 0;
  if (!client_.CreateRoom(dialog.RoomType(), dialog.Privacy(), name,
                          dialog.Description(), dialog.MemberIds(), room_id, error)) {
    chat_status_->setText(QString("Create room failed: %1").arg(QString::fromStdString(error)));
    return;
  }
  chat_status_->setText(QString("Room %1 created.").arg(room_id));
  RefreshRoomList();
  SelectRoomById(room_id);
}

void MainWindow::HandleRoomSelected() {
  const int row = room_list_->currentRow();
  if (row < 0 || row >= static_cast<int>(rooms_.size())) {
    current_room_id_ = 0;
    last_message_id_ = 0;
    members_.clear();
    ClearMessages();
    message_input_->setEnabled(false);
    send_button_->setEnabled(false);
    room_title_label_->setText("Select a room");
    room_meta_label_->setText("Choose a room to start chatting");
    return;
  }

  const auto& room = rooms_[row];
  current_room_id_ = room.chat_id;
  last_message_id_ = 0;
  ClearMessages();
  message_input_->setEnabled(true);
  send_button_->setEnabled(true);
  room_title_label_->setText(room.room_name.empty()
                                 ? QString("(room %1)").arg(room.chat_id)
                                 : QString::fromStdString(room.room_name));
  room_meta_label_->setText(QString("%1 · %2")
                                .arg(QString::fromStdString(room.room_type),
                                     QString::fromStdString(room.room_privacy)));
  RefreshMembers();
  RefreshCurrentRoom();
  message_input_->setFocus();
}

void MainWindow::HandleSend() {
  const QString text = message_input_->text().trimmed();
  if (text.isEmpty() || current_room_id_ == 0) {
    return;
  }
  std::string error;
  if (!client_.SendMessage(current_room_id_, text.toStdString(), error)) {
    chat_status_->setText(QString("Send failed: %1").arg(QString::fromStdString(error)));
    return;
  }
  message_input_->clear();
  chat_status_->clear();
  RefreshCurrentRoom();
}

void MainWindow::RefreshCurrentRoom() {
  if (current_room_id_ == 0) {
    return;
  }
  std::vector<velo::MessageInfo> messages;
  std::string error;
  if (!client_.GetMessages(current_room_id_, 100, messages, error)) {
    chat_status_->setText(QString("Could not load messages: %1").arg(QString::fromStdString(error)));
    return;
  }
  const std::int64_t newest = messages.empty() ? 0 : messages.back().message_id;
  if (newest == last_message_id_) {
    return;
  }
  last_message_id_ = newest;

  ClearMessages();
  for (const auto& message : messages) {
    AppendMessage(message);
  }

  QTimer::singleShot(0, this, [this] {
    if (auto* scrollbar = messages_scroll_->verticalScrollBar()) {
      scrollbar->setValue(scrollbar->maximum());
    }
  });
}

void MainWindow::RefreshMembers() {
  if (current_room_id_ == 0) {
    return;
  }
  std::vector<velo::MemberInfo> members;
  std::string error;
  if (!client_.ListRoomMembers(current_room_id_, members, error)) {
    chat_status_->setText(QString("Could not load members: %1").arg(QString::fromStdString(error)));
    return;
  }

  members_.clear();
  for (const auto& member : members) {
    members_.emplace(member.user_id, member);
  }

  QString room_type;
  QString room_privacy;
  for (const auto& room : rooms_) {
    if (room.chat_id == current_room_id_) {
      room_type = QString::fromStdString(room.room_type);
      room_privacy = QString::fromStdString(room.room_privacy);
      break;
    }
  }
  room_meta_label_->setText(QString("%1 · %2 · %3 member(s)")
                                .arg(room_type, room_privacy)
                                .arg(members_.size()));
}

void MainWindow::ClearMessages() {
  while (messages_layout_->count() > 1) {
    QLayoutItem* item = messages_layout_->takeAt(0);
    if (item == nullptr) {
      break;
    }
    if (QWidget* widget = item->widget()) {
      widget->hide();
      widget->deleteLater();
    }
    delete item;
  }
}

void MainWindow::AppendMessage(const velo::MessageInfo& message) {
  auto* row = new QWidget(messages_container_);
  row->setStyleSheet("background: transparent;");
  auto* row_layout = new QVBoxLayout(row);
  row_layout->setContentsMargins(0, 0, 0, 0);
  row_layout->setSpacing(2);

  auto* header_row = new QWidget(row);
  header_row->setStyleSheet("background: transparent;");
  auto* header_layout = new QHBoxLayout(header_row);
  header_layout->setContentsMargins(0, 0, 0, 0);
  header_layout->setSpacing(8);

  auto* author_label = new QLabel(header_row);
  author_label->setObjectName(RoleFor(message.sender_id) == "owner" ? "msgAuthorOwner" : "msgAuthor");
  author_label->setTextFormat(Qt::PlainText);
  author_label->setText(DisplayNameFor(message.sender_id));
  header_layout->addWidget(author_label);

  const QString time = QDateTime::fromSecsSinceEpoch(message.created_at).toString("HH:mm");
  auto* time_label = new QLabel(time, header_row);
  time_label->setObjectName("msgTime");
  header_layout->addWidget(time_label);
  header_layout->addStretch(1);

  auto* content_label = new QLabel(row);
  content_label->setObjectName("msgContent");
  content_label->setTextFormat(Qt::PlainText);
  content_label->setText(QString::fromStdString(message.content));
  content_label->setWordWrap(true);
  content_label->setTextInteractionFlags(Qt::TextSelectableByMouse);

  row_layout->addWidget(header_row);
  row_layout->addWidget(content_label);

  messages_layout_->insertWidget(messages_layout_->count() - 1, row);
}

QString MainWindow::DisplayNameFor(std::int64_t user_id) const {
  if (user_id == user_id_) {
    return "you";
  }
  const auto it = members_.find(user_id);
  if (it != members_.end()) {
    if (!it->second.name.empty()) {
      return QString::fromStdString(it->second.name);
    }
    if (!it->second.username.empty()) {
      return QString::fromStdString(it->second.username);
    }
  }
  return QString("user %1").arg(user_id);
}

QString MainWindow::RoleFor(std::int64_t user_id) const {
  const auto it = members_.find(user_id);
  if (it == members_.end()) {
    return {};
  }
  return QString::fromStdString(it->second.role);
}

void MainWindow::RefreshRoomList() {
  std::vector<velo::RoomInfo> rooms;
  std::string error;
  if (!client_.ListRooms(rooms, error)) {
    chat_status_->setText(QString("Could not load rooms: %1").arg(QString::fromStdString(error)));
    return;
  }
  const std::int64_t selected_id = current_room_id_;
  rooms_ = std::move(rooms);

  room_list_->blockSignals(true);
  room_list_->clear();
  int selected_row = -1;
  for (int i = 0; i < static_cast<int>(rooms_.size()); ++i) {
    const auto& room = rooms_[i];
    const QString name = room.room_name.empty() ? QString("(room %1)").arg(room.chat_id)
                                                : QString::fromStdString(room.room_name);
    auto* item = new QListWidgetItem(QString("%1\n%2 · %3 · %4 member(s)")
                                         .arg(name, QString::fromStdString(room.room_type),
                                              QString::fromStdString(room.room_privacy))
                                         .arg(room.member_count),
                                     room_list_);
    item->setToolTip(QString("Room ID: %1").arg(room.chat_id));
    if (room.chat_id == selected_id) {
      selected_row = i;
    }
  }
  if (selected_row >= 0) {
    room_list_->setCurrentRow(selected_row);
  }
  room_list_->blockSignals(false);
}
