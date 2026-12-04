#define WIN32_LEAN_AND_MEAN

#include <WinSock2.h>
#include <WS2tcpip.h>

#include <iostream>
#include <string>
#include <thread>

#pragma comment(lib, "Ws2_32.lib")

bool SendAll(SOCKET sock, const std::string& message)
{
	int totalSent = 0;
	int size = static_cast<int>(message.size());

	while (totalSent < size)
	{
		int sent = send(
			sock,
			message.data() + totalSent,
			size - totalSent,
			0
		);

		if (sent == SOCKET_ERROR || sent == 0)
		{
			std::cerr << "Send Error\n";
			return false;
		}

		totalSent += sent;
	}

	return true;
}

void ReceiveLoop(SOCKET sock)
{
	char buffer[1024];
	std::string pending;

	while (true)
	{
		int received = recv(
			sock,
			buffer,
			sizeof(buffer),
			0
		);

		if (received == 0)
		{
			std::cout << "\nServer Disconnected\n";
			break;
		}

		if (received == SOCKET_ERROR)
		{
			std::cerr << "\nRecv Error: " << WSAGetLastError() << "\n";
			break;
		}

		pending.append(buffer, received);

		size_t pos;

		while ((pos = pending.find('\n')) != std::string::npos)
		{
			std::string message = pending.substr(0, pos);

			if (!message.empty() && message.back() == '\r')
			{
				message.pop_back();
			}

			std::cout << "\n" << message << "\n";

			pending.erase(0, pos + 1);
		}

		if (pending.size() > 65536)
		{
			std::cerr << "Message Too Large\n";
			break;
		}
	}
}

int main()
{
	// 1. Winsock 初期化
	WSADATA wsaData{};

	int result = WSAStartup(MAKEWORD(2, 2), &wsaData);
	if (result != 0)
	{
		std::cerr << "WSAStartUp Failed\n";
		return 1;
	}

	// 2. TCP Socket生成
	SOCKET sock = socket(AF_INET, SOCK_STREAM, IPPROTO_TCP);

	if (sock == INVALID_SOCKET)
	{
		std::cerr << "Socket Error\n";
		WSACleanup();
		return 1;
	}

	// 3. サーバーアドレス設定
	sockaddr_in serverAddr{};
	serverAddr.sin_family = AF_INET;
	serverAddr.sin_port = htons(7780);

	if (InetPtonA(AF_INET, "127.0.0.1", &serverAddr.sin_addr) != 1)
	{
		std::cerr << "Invalid IP Address\n";
		closesocket(sock);
		WSACleanup();
		return 1;
	}

	// 4. Connect TCP
	if (connect(
		sock,
		reinterpret_cast<sockaddr*>(&serverAddr),
		sizeof(serverAddr)) == SOCKET_ERROR)
	{
		std::cerr << "Connect Error: " << WSAGetLastError << "\n";

		closesocket(sock);
		WSACleanup();
		return 1;
	}

	std::cout << "Connected to Go Chat Server!\n";
	std::cout << "Type /quit to exit\n";

	// 5. 受信Thread
	std::thread receiveThread(ReceiveLoop, sock);

	// 6. MainThreadで入力
	std::string message;

	while (std::getline(std::cin, message))
	{
		if (message == "/quit")
		{
			break;
		}

		if (message.empty())
		{
			continue;
		}

		message += "\n";

		if (!SendAll(sock, message))
		{
			break;
		}
	}

	// 7. 受信Thread終了
	shutdown(sock, SD_BOTH);
	receiveThread.join();

	closesocket(sock);
	WSACleanup();

	return 0;
}