#include <sdbus-c++/sdbus-c++.h>

#include <exception>
#include <iostream>
#include <string>

#include "../shared/dbus_contract.hpp"

#ifndef GSUS_VERSION
#define GSUS_VERSION "development"
#endif

#ifndef GSUS_SDBUSCPP_MAJOR
#define GSUS_SDBUSCPP_MAJOR 1
#endif

namespace {

void print_usage(std::ostream& output) {
    output << "Usage: gsus --version | ping | --help\n";
}

int ping() {
    try {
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

        std::string response;
        proxy->callMethod("Ping")
            .onInterface(interface_name)
            .storeResultsTo(response);

        std::cout << response << '\n';
        return 0;
    } catch (const sdbus::Error& error) {
        const std::string error_name{error.getName()};
        if (error_name == "org.freedesktop.DBus.Error.ServiceUnknown" ||
            error_name == "org.freedesktop.DBus.Error.NameHasNoOwner") {
            std::cerr << "gsus: daemon is not running; start it with "
                         "systemctl --user start gsus.service\n";
        } else {
            std::cerr << "gsus: ping failed: " << error.getMessage() << '\n';
        }
        return 1;
    } catch (const std::exception& error) {
        std::cerr << "gsus: ping failed: " << error.what() << '\n';
        return 1;
    }
}

}  // namespace

int main(int argc, char* argv[]) {
    if (argc == 1) {
        std::cout << "TUI not implemented yet\n";
        return 0;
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
    }

    print_usage(std::cerr);
    return 2;
}
