#include <sdbus-c++/sdbus-c++.h>

#include <cerrno>
#include <chrono>
#include <csignal>
#include <cstring>
#include <exception>
#include <iostream>
#include <poll.h>
#include <signal.h>
#include <string>
#include <sys/types.h>
#include <sys/wait.h>
#include <termios.h>
#include <thread>
#include <unistd.h>
#include <utility>
#include <vector>

#include "../shared/dbus_contract.hpp"

#ifndef GSUS_VERSION
#define GSUS_VERSION "development"
#endif

#ifndef GSUS_SDBUSCPP_MAJOR
#define GSUS_SDBUSCPP_MAJOR 1
#endif

namespace {

volatile std::sig_atomic_t interrupted = 0;

struct DaemonStatus {
    bool available{false};
    std::string auth_status{"unknown"};
    std::string message;
};

void handle_interrupt(int) {
    interrupted = 1;
}

void print_usage(std::ostream& output) {
    output << "Usage: gsus [-v|--version | -h|--help | ping | login | logout | ls]\n";
}

bool is_daemon_unavailable(const sdbus::Error& error) {
    const std::string name{error.getName()};
    return name == "org.freedesktop.DBus.Error.ServiceUnknown" ||
           name == "org.freedesktop.DBus.Error.NameHasNoOwner";
}

void print_daemon_error(const sdbus::Error& error, const std::string& action) {
    if (is_daemon_unavailable(error)) {
        std::cerr << "gsus: daemon is not running; start it with "
                     "systemctl --user start gsus.service\n";
    } else {
        std::cerr << "gsus: " << action << " failed: " << error.getMessage() << '\n';
    }
}

template <typename Function>
auto with_daemon_proxy(Function&& function) {
#if GSUS_SDBUSCPP_MAJOR >= 2
    auto proxy = sdbus::createProxy(
        sdbus::ServiceName{gsus::dbus_contract::service_name},
        sdbus::ObjectPath{gsus::dbus_contract::object_path});
    const sdbus::InterfaceName interface_name{gsus::dbus_contract::interface_name};
#else
    auto proxy = sdbus::createProxy(
        gsus::dbus_contract::service_name,
        gsus::dbus_contract::object_path);
    const std::string interface_name{gsus::dbus_contract::interface_name};
#endif
    return std::forward<Function>(function)(*proxy, interface_name);
}

int ping() {
    try {
        const auto response = with_daemon_proxy([](auto& proxy, const auto& interface_name) {
            std::string response;
            proxy.callMethod("Ping")
                .onInterface(interface_name)
                .storeResultsTo(response);
            return response;
        });
        std::cout << response << '\n';
        return 0;
    } catch (const sdbus::Error& error) {
        print_daemon_error(error, "ping");
        return 1;
    } catch (const std::exception& error) {
        std::cerr << "gsus: ping failed: " << error.what() << '\n';
        return 1;
    }
}

DaemonStatus read_daemon_status() {
    try {
        return with_daemon_proxy([](auto& proxy, const auto& interface_name) {
            DaemonStatus status;
            proxy.callMethod("GetStatus")
                .onInterface(interface_name)
                .storeResultsTo(status.auth_status, status.message);
            status.available = true;
            return status;
        });
    } catch (const sdbus::Error& error) {
        if (!is_daemon_unavailable(error)) {
            return {true, "unknown", error.getMessage()};
        }
        return {false, "unknown", "Start it with systemctl --user start gsus.service."};
    } catch (const std::exception& error) {
        return {true, "unknown", error.what()};
    }
}

int open_browser(const std::string& url) {
    const pid_t child = fork();
    if (child < 0) {
        return -1;
    }
    if (child == 0) {
        execlp("xdg-open", "xdg-open", url.c_str(), static_cast<char*>(nullptr));
        _exit(127);
    }

    int status = 0;
    while (waitpid(child, &status, 0) < 0) {
        if (errno == EINTR && interrupted) {
            kill(child, SIGTERM);
            waitpid(child, &status, 0);
            return -1;
        }
        if (errno != EINTR) {
            return -1;
        }
    }
    return WIFEXITED(status) ? WEXITSTATUS(status) : -1;
}

bool cancel_login() {
    try {
        with_daemon_proxy([](auto& proxy, const auto& interface_name) {
            proxy.callMethod("CancelLogin").onInterface(interface_name);
        });
        return true;
    } catch (...) {
        return false;
    }
}

int login() {
    std::string authorization_url;
    try {
        authorization_url = with_daemon_proxy([](auto& proxy, const auto& interface_name) {
            std::string url;
            proxy.callMethod("BeginLogin")
                .onInterface(interface_name)
                .storeResultsTo(url);
            return url;
        });
    } catch (const sdbus::Error& error) {
        print_daemon_error(error, "login");
        return 1;
    } catch (const std::exception& error) {
        std::cerr << "gsus: login failed: " << error.what() << '\n';
        return 1;
    }

    interrupted = 0;
    const auto previous_handler = std::signal(SIGINT, handle_interrupt);
    if (open_browser(authorization_url) != 0) {
        std::cerr << "gsus: couldn't open a browser automatically. Open this URL to sign in:\n"
                  << authorization_url << "\n";
    } else {
        std::cout << "Complete sign-in in your browser. Waiting for Google...\n";
    }

    const auto deadline = std::chrono::steady_clock::now() + std::chrono::minutes(5);
    while (std::chrono::steady_clock::now() < deadline) {
        if (interrupted) {
            cancel_login();
            std::signal(SIGINT, previous_handler);
            std::cerr << "gsus: sign-in cancelled\n";
            return 130;
        }

        const auto status = read_daemon_status();
        if (!status.available) {
            cancel_login();
            std::signal(SIGINT, previous_handler);
            std::cerr << "gsus: daemon stopped while sign-in was in progress\n";
            return 1;
        }
        if (status.auth_status == "signed_in") {
            std::signal(SIGINT, previous_handler);
            std::cout << "Signed in to Google Drive.\n";
            return 0;
        }
        if (status.auth_status != "authenticating") {
            std::signal(SIGINT, previous_handler);
            std::cerr << "gsus: sign-in did not complete";
            if (!status.message.empty()) {
                std::cerr << ": " << status.message;
            }
            std::cerr << '\n';
            return 1;
        }
        std::this_thread::sleep_for(std::chrono::milliseconds(500));
    }

    cancel_login();
    std::signal(SIGINT, previous_handler);
    std::cerr << "gsus: sign-in timed out\n";
    return 1;
}

int logout() {
    try {
        with_daemon_proxy([](auto& proxy, const auto& interface_name) {
            proxy.callMethod("Logout").onInterface(interface_name);
        });
        std::cout << "Signed out of Google Drive.\n";
        return 0;
    } catch (const sdbus::Error& error) {
        print_daemon_error(error, "logout");
        return 1;
    } catch (const std::exception& error) {
        std::cerr << "gsus: logout failed: " << error.what() << '\n';
        return 1;
    }
}

int list_root_files() {
    try {
        const auto names = with_daemon_proxy([](auto& proxy, const auto& interface_name) {
            std::vector<std::string> names;
            proxy.callMethod("ListRootFiles")
                .onInterface(interface_name)
                .withTimeout(std::chrono::minutes(2))
                .storeResultsTo(names);
            return names;
        });
        for (const auto& name : names) {
            std::cout << name << '\n';
        }
        return 0;
    } catch (const sdbus::Error& error) {
        print_daemon_error(error, "list files");
        return 1;
    } catch (const std::exception& error) {
        std::cerr << "gsus: list files failed: " << error.what() << '\n';
        return 1;
    }
}

void render_status(const DaemonStatus& status) {
    std::cout << "\033[2J\033[H"
              << "gsus status\n\n"
              << "Daemon: " << (status.available ? "running" : "not running") << '\n';

    std::string auth_label;
    if (!status.available) {
        auth_label = "unknown";
    } else if (status.auth_status == "signed_in") {
        auth_label = "signed in";
    } else if (status.auth_status == "signed_out") {
        auth_label = "signed out (run `gsus login`)";
    } else if (status.auth_status == "reauth_required") {
        auth_label = "sign-in required (run `gsus login`)";
    } else if (status.auth_status == "authenticating") {
        auth_label = "sign-in in progress";
    } else if (status.auth_status == "unavailable") {
        auth_label = "unavailable";
    } else {
        auth_label = status.auth_status;
    }
    std::cout << "Google Drive: " << auth_label << '\n';
    if (!status.message.empty()) {
        std::cout << "\n" << status.message << '\n';
    }
    std::cout << "\nPress Esc or Ctrl+C to exit.\n" << std::flush;
}

class TerminalMode {
public:
    TerminalMode() {
        if (tcgetattr(STDIN_FILENO, &original_) != 0) {
            return;
        }
        termios raw = original_;
        raw.c_iflag &= static_cast<tcflag_t>(~(BRKINT | ICRNL | INPCK | ISTRIP | IXON));
        raw.c_oflag |= static_cast<tcflag_t>(OPOST | ONLCR);
        raw.c_cflag |= CS8;
        raw.c_lflag &= static_cast<tcflag_t>(~(ECHO | ICANON | IEXTEN | ISIG));
        raw.c_cc[VMIN] = 0;
        raw.c_cc[VTIME] = 0;
        active_ = tcsetattr(STDIN_FILENO, TCSAFLUSH, &raw) == 0;
    }

    ~TerminalMode() {
        restore();
    }

    bool active() const {
        return active_;
    }

    void restore() {
        if (active_) {
            tcsetattr(STDIN_FILENO, TCSAFLUSH, &original_);
            active_ = false;
        }
    }

private:
    termios original_{};
    bool active_{false};
};

int tui() {
    if (!isatty(STDIN_FILENO) || !isatty(STDOUT_FILENO)) {
        const auto status = read_daemon_status();
        std::cout << "Daemon: " << (status.available ? "running" : "not running") << '\n';
        std::cout << "Google Drive: " << (status.available ? status.auth_status : "unknown") << '\n';
        if (!status.message.empty()) {
            std::cout << status.message << '\n';
        }
        return status.available ? 0 : 1;
    }

    TerminalMode terminal;
    if (!terminal.active()) {
        std::cerr << "gsus: couldn't switch the terminal to interactive mode\n";
        return 1;
    }

    interrupted = 0;
    const auto previous_handler = std::signal(SIGINT, handle_interrupt);
    const auto previous_term_handler = std::signal(SIGTERM, handle_interrupt);
    while (!interrupted) {
        render_status(read_daemon_status());

        pollfd input{};
        input.fd = STDIN_FILENO;
        input.events = POLLIN;
        const int poll_result = poll(&input, 1, 1000);
        if (poll_result > 0 && (input.revents & POLLIN) != 0) {
            char keys[16]{};
            const ssize_t count = read(STDIN_FILENO, keys, sizeof(keys));
            for (ssize_t index = 0; index < count; ++index) {
                if (keys[index] == '\x1b' || keys[index] == '\x03') {
                    interrupted = 1;
                    break;
                }
            }
        } else if (poll_result < 0 && errno != EINTR) {
            std::cerr << "gsus: terminal input failed: " << std::strerror(errno) << '\n';
            break;
        }
    }
    terminal.restore();
    std::cout << "\033[2J\033[H" << std::flush;
    std::signal(SIGINT, previous_handler);
    std::signal(SIGTERM, previous_term_handler);
    return 0;
}

}  // namespace

int main(int argc, char* argv[]) {
    if (argc == 1) {
        return tui();
    }

    if (argc == 2) {
        const std::string command(argv[1]);
        if (command == "--version" || command == "-v") {
            std::cout << GSUS_VERSION << '\n';
            return 0;
        }
        if (command == "--help" || command == "-h") {
            print_usage(std::cout);
            return 0;
        }
        if (command == "ping") {
            return ping();
        }
        if (command == "login") {
            return login();
        }
        if (command == "logout") {
            return logout();
        }
        if (command == "ls") {
            return list_root_files();
        }
    }

    print_usage(std::cerr);
    return 2;
}
