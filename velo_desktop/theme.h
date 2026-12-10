#pragma once

// Discord-inspired dark palette (Fluxer-style). Single accent, layered
// neutral panels, rounded inputs. Applied application-wide.
inline constexpr char kAppStyle[] = R"QSS(
QWidget {
  background: #1e1f22;
  color: #dbdee1;
  font-family: "Inter", "Cantarell", "Noto Sans", sans-serif;
  font-size: 13px;
}

/* ---------- cards / panels ---------- */
QFrame#authCard {
  background: #2b2d31;
  border-radius: 14px;
  border: 1px solid #232428;
}
QWidget#sidebar {
  background: #2b2d31;
  border-right: 1px solid #232428;
}
QWidget#chatHeader {
  background: #313338;
  border-bottom: 1px solid #26282c;
}
QWidget#inputBar {
  background: #313338;
}
QScrollArea#messagesArea {
  background: #313338;
  border: none;
}
QWidget#messagesContainer {
  background: #313338;
}

/* ---------- typography helpers ---------- */
QLabel {
  background: transparent;
}
QLabel#brandTitle {
  font-size: 28pt;
  font-weight: 800;
  color: #ffffff;
  letter-spacing: 1px;
}
QLabel#brandTag {
  color: #949ba4;
  font-size: 10pt;
}
QLabel#sectionLabel {
  color: #949ba4;
  font-size: 8pt;
  font-weight: 700;
  letter-spacing: 1.5px;
  padding: 6px 4px 2px 4px;
}
QLabel#roomTitle {
  font-size: 15pt;
  font-weight: 700;
  color: #f2f3f5;
}
QLabel#roomMeta {
  color: #949ba4;
  font-size: 9pt;
}
QLabel#msgAuthor {
  font-size: 10.5pt;
  font-weight: 700;
  color: #f2f3f5;
}
QLabel#msgAuthorOwner {
  font-size: 10.5pt;
  font-weight: 700;
  color: #f0b232;
}
QLabel#msgTime {
  color: #80848e;
  font-size: 8pt;
}
QLabel#msgContent {
  color: #dbdee1;
  font-size: 11pt;
}
QLabel#userName {
  color: #f2f3f5;
  font-weight: 700;
  font-size: 10pt;
}
QLabel#userSub {
  color: #949ba4;
  font-size: 8.5pt;
}
QLabel#errorLabel { color: #f23f43; }
QLabel#okLabel { color: #23a55a; }

/* ---------- inputs ---------- */
QLineEdit, QComboBox {
  background: #1e1f22;
  border: 1px solid #232428;
  border-radius: 8px;
  padding: 10px 12px;
  color: #dbdee1;
  selection-background-color: #4752c4;
}
QLineEdit:focus, QComboBox:focus {
  border: 1px solid #5865f2;
}
QLineEdit#messageInput {
  background: #383a40;
  border: 1px solid transparent;
  border-radius: 10px;
  padding: 12px 14px;
  font-size: 11pt;
}
QLineEdit#messageInput:focus {
  border: 1px solid #5865f2;
  background: #3f4147;
}
QComboBox::drop-down { border: none; width: 24px; }

/* ---------- buttons ---------- */
QPushButton#primaryButton {
  background: #5865f2;
  color: #ffffff;
  border: none;
  border-radius: 8px;
  padding: 11px 16px;
  font-weight: 700;
  font-size: 11pt;
}
QPushButton#primaryButton:hover { background: #4752c4; }
QPushButton#primaryButton:pressed { background: #3c45a5; }
QPushButton#primaryButton:disabled { background: #3f4147; color: #949ba4; }

QPushButton#ghostButton {
  background: transparent;
  color: #dbdee1;
  border: 1px solid #3f4147;
  border-radius: 7px;
  padding: 7px 12px;
}
QPushButton#ghostButton:hover { background: #35373c; border-color: #4e5058; }

QPushButton#newRoomButton {
  background: #5865f2;
  color: #ffffff;
  border: none;
  border-radius: 8px;
  padding: 9px 12px;
  font-weight: 600;
  text-align: center;
}
QPushButton#newRoomButton:hover { background: #4752c4; }

QPushButton#sendButton {
  background: #5865f2;
  color: #ffffff;
  border: none;
  border-radius: 10px;
  padding: 0 18px;
  font-weight: 700;
}
QPushButton#sendButton:hover { background: #4752c4; }
QPushButton#sendButton:disabled { background: #3f4147; color: #80848e; }

/* ---------- tabs ---------- */
QTabWidget::pane { border: none; background: transparent; }
QTabBar { background: transparent; }
QStackedWidget { background: transparent; }
QWidget#authPage { background: transparent; }
QTabBar::tab {
  background: transparent;
  color: #949ba4;
  padding: 8px 18px;
  border: none;
  font-weight: 600;
}
QTabBar::tab:selected { color: #ffffff; border-bottom: 2px solid #5865f2; }

/* ---------- room list ---------- */
QListWidget#roomList {
  background: transparent;
  border: none;
  outline: none;
}
QListWidget#roomList::item {
  color: #b5bac1;
  padding: 8px 10px;
  border-radius: 8px;
  margin: 2px 6px;
}
QListWidget#roomList::item:hover { background: #35373c; color: #dbdee1; }
QListWidget#roomList::item:selected { background: #404249; color: #ffffff; }

/* ---------- scrollbars ---------- */
QScrollBar:vertical {
  background: transparent;
  width: 10px;
  margin: 2px;
}
QScrollBar::handle:vertical {
  background: #3f4147;
  border-radius: 5px;
  min-height: 30px;
}
QScrollBar::handle:vertical:hover { background: #4e5058; }
QScrollBar::add-line:vertical, QScrollBar::sub-line:vertical { height: 0; }
)QSS";
