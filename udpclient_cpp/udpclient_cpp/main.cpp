#include <WinSock2.h>
#include <WS2tcpip.h>
#include <iostream>
#include <string>
#include <cstdint>
#include <cstring>
#include <vector>
#include <chrono>
#include <thread>

#pragma comment(lib, "Ws2_32.lib")

bool SendMoveWithRetry(SOCKET sock, const sockaddr_in& serverAddr, uint32_t sequence, const std::string& position)
{
	std::vector<char> packet(4 + position.size());

	// Big Endianに変換
	uint32_t networkSeq = htonl(sequence);

	std::memcpy(packet.data(), &networkSeq, 4);
	std::memcpy(packet.data() + 4, position.data(), position.size());

	for (int attempt = 1; attempt <= 3; attempt++)
	{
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

		std::cout << "[Send] Seq=" << sequence << " Attempt=" << attempt << "\n";

		// ACK 受信待機
		char buffer[64]{};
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
				std::cout << "[Timeout] Retry...\n";
				continue;
			}

			std::cerr << "Recv Error: " << error << "\n";
			return false;
		}

		if (received != 4 ||
			senderAddr.sin_family != AF_INET ||
			senderAddr.sin_port != serverAddr.sin_port ||
			senderAddr.sin_addr.s_addr != serverAddr.sin_addr.s_addr)
		{
			std::cout << "[Invalid ACK]\n";
			continue;
		}

		uint32_t networkAck{};
		std::memcpy(&networkAck, buffer, 4);

		uint32_t ackSeq = ntohl(networkAck);

		if (ackSeq == sequence)
		{
			std::cout << "[ACK Received] Seq=" << ackSeq << "\n";
			return true;
		}

		std::cout << "[Unexpected ACK] Seq=" << ackSeq << "\n";
	}

	std::cout << "[Failed] Max Retries\n";

	return false;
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

	// 3. Goサーバーアドレス設定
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

	// 4.　受信 TimeOut　設定
	DWORD timeoutMs = 500;

	if (setsockopt(
		sock,
		SOL_SOCKET,
		SO_RCVTIMEO,
		reinterpret_cast<const char*>(&timeoutMs),
		sizeof(timeoutMs)
	) == SOCKET_ERROR)
	{
		std::cerr << "Timeout Setting Error\n";
		closesocket(sock);
		WSACleanup();
		return 1;
	}

	// 5. Send
	bool success = SendMoveWithRetry(
		sock,
		serverAddr,
		4,
		"40,50"
	);

	std::cout << (success ? "Success!" : "Failed!") << '\n';

	// 6. 整理
	closesocket(sock);
	WSACleanup();

	return 0;
}