#include <WinSock2.h>
#include <WS2tcpip.h>
#include <iostream>
#include <string>
#include <cstdint>
#include <cstring>
#include <vector>

#pragma comment(lib, "Ws2_32.lib")

bool SendMove(SOCKET sock, const sockaddr_in& serverAddr, uint32_t sequence, const std::string& position)
{
	std::vector<char> packet(4 + position.size());

	// Big Endianに変換
	uint32_t networkSeq = htonl(sequence);

	std::memcpy(packet.data(), &networkSeq, 4);

	std::memcpy(packet.data() + 4, position.data(), position.size());

	int sent = sendto(
		sock,
		packet.data(),
		static_cast<int>(packet.size()),
		0,
		reinterpret_cast<const sockaddr*>(&serverAddr),
		sizeof(serverAddr)
	);

	if (sent == SOCKET_ERROR)
	{
		std::cerr << "Send Error: " << WSAGetLastError() << "\n";
		return false;
	}

	std::cout << "Sent Seq= " << sequence << " Position= " << position << "\n";

	return true;
}

int main()
{
	// 1. Windows Socket　初期化
	WSADATA wsaData{};

	int result = WSAStartup(MAKEWORD(2, 2), &wsaData);
	if (result != 0)
	{
		std::cerr << "WSAStartup Failed: " << result << "\n";
		return 1;
	}

	// 2. UPD Socket 生成
	SOCKET sock = socket(AF_INET, SOCK_DGRAM, IPPROTO_UDP);
	if (sock == INVALID_SOCKET) 
	{
		std::cerr << "Socket Error: " << WSAGetLastError() << "\n";
		WSACleanup();
		return 1;
	}

	// 3.　受信 TimeOut　設定
	DWORD timeout = 3000;
	setsockopt(
		sock, SOL_SOCKET, SO_RCVTIMEO,
		reinterpret_cast<const char*>(&timeout),
		sizeof(timeout)
	);

	// 4. Goサーバーアドレス設定
	sockaddr_in serverAddr{};
	serverAddr.sin_family = AF_INET;
	serverAddr.sin_port = htons(7778);

	if (InetPtonA(AF_INET, "127.0.0.1", &serverAddr.sin_addr) != 1)
	{
		std::cerr << "Invalid server address\n";
		closesocket(sock);
		WSACleanup();
		return 1;
	}

	// 5. Datagram 転送
	SendMove(sock, serverAddr, 1, "10, 20");
	SendMove(sock, serverAddr, 3, "30, 40");
	SendMove(sock, serverAddr, 2, "20, 30");

	while (true)
	{
		// 6. GoサーバーにEcho受信
		char buffer[1024]{};
		sockaddr_in senderAddr{};
		int addrLen = sizeof(senderAddr);

		int received = recvfrom(
			sock,
			buffer,
			sizeof(buffer),
			0,
			reinterpret_cast<sockaddr*>(&senderAddr),
			&addrLen
		);

		if (received == SOCKET_ERROR)
		{
			int error = WSAGetLastError();

			if (error == WSAETIMEDOUT)
			{
				std::cerr << "Receive Timeout\n";
				break;
			}

			std::cerr << "Recv Error: " << error << "\n";
			break;
		}

		std::cout << "Received: " << std::string(buffer, received) << "\n";
	}

	// 7. 整理
	closesocket(sock);
	WSACleanup();

	return 0;
}