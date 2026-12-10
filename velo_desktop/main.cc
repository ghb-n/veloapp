#include <QApplication>
#include <QTimer>

#include <cstdlib>
#include <cstring>

#include "mainwindow.h"

// Hidden flags for capturing screenshots without a display:
//   --screenshot <path>   grab the window after a delay and save as image, then quit
//   --delay <ms>          delay before grabbing (default 1500)
//   --login <email> <password>
//   --room <room_id>      select this room after login
// Render offscreen with QT_QPA_PLATFORM=offscreen.
int main(int argc, char** argv) {
  QApplication app(argc, argv);
  app.setApplicationName("velo");
  app.setOrganizationName("veloapp");

  QString screenshot_path;
  int delay_ms = 1500;
  std::string login_email, login_password;
  std::int64_t room_id = 0;

  for (int i = 1; i < argc; ++i) {
    const std::string arg = argv[i];
    auto next = [&](const char* flag) -> std::string {
      if (i + 1 >= argc) {
        qFatal("missing value for %s", flag);
      }
      return argv[++i];
    };
    if (arg == "--screenshot") {
      screenshot_path = QString::fromStdString(next("--screenshot"));
    } else if (arg == "--delay") {
      delay_ms = std::atoi(next("--delay").c_str());
    } else if (arg == "--login") {
      login_email = next("--login");
      login_password = next("--login");
    } else if (arg == "--room") {
      room_id = std::atoll(next("--room").c_str());
    }
  }

  MainWindow window;
  window.resize(1000, 640);
  window.show();

  if (!login_email.empty()) {
    window.PerformLogin(login_email, login_password);
  }
  if (room_id != 0) {
    window.SelectRoomById(room_id);
  }

  if (!screenshot_path.isEmpty()) {
    MainWindow* w = &window;
    QTimer::singleShot(delay_ms, [&app, w, screenshot_path]() {
      w->grab().save(screenshot_path);
      app.quit();
    });
  }

  return app.exec();
}
