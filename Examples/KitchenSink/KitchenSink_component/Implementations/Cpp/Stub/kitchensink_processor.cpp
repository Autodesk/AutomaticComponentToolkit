/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CProcessor

*/

#include "kitchensink_processor.hpp"
#include "kitchensink_interfaceexception.hpp"
#include "kitchensink_counter.hpp"
#include <algorithm>
#include <vector>

// Include custom headers here.


using namespace KitchenSink::Impl;

/*************************************************************************************************************************
 Class definition of CProcessor 
**************************************************************************************************************************/

void CProcessor::SetProgressCallback(const KitchenSink::ProgressCallback pProgressCallback, const KitchenSink_pvoid pUserData)
{
	m_pProgressCallback = pProgressCallback;
	m_pProgressUserData = pUserData;
}

KitchenSink_uint32 CProcessor::Run()
{
	const double progress[3] = { 0.0, 0.5, 1.0 };
	const KitchenSink::ePhase phases[3] = { KitchenSink::ePhase::Started, KitchenSink::ePhase::Running, KitchenSink::ePhase::Finished };
	KitchenSink_uint32 nSteps = 0;
	for (int i = 0; i < 3; i++) {
		nSteps++;
		if (m_pProgressCallback) {
			bool bAbort = false;
			m_pProgressCallback(&bAbort, progress[i], phases[i], m_pProgressUserData);
			if (bAbort)
				break;
		}
	}
	return nSteps;
}

KitchenSink_uint64 CProcessor::TransformAll(const KitchenSink::TransformCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint32 * pValuesBuffer)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	KitchenSink_uint64 nSum = 0;
	for (KitchenSink_uint64 i = 0; i < nValuesBufferSize; i++) {
		KitchenSink_uint32 nResult = 0;
		pCallback(pValuesBuffer[i], pUserData, &nResult);
		nSum += nResult;
	}
	return nSum;
}

bool CProcessor::AskCallback(const KitchenSink::OutParamCallback pCallback, const KitchenSink_single fInput)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	bool bAnswer = false;
	pCallback(fInput, &bAnswer);
	return bAnswer;
}

bool CProcessor::Notify(const KitchenSink::DescribeCallback pCallback, const KitchenSink_pvoid pUserData)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	KitchenSink::sVec3 point = { { 1.0f, 2.0f, 3.0f } };
	const KitchenSink_single samples[2] = { 1.5f, 2.5f };
	bool bAccepted = false;
	pCallback(&bAccepted, "hello", &point, 2, samples, reinterpret_cast<KitchenSink_pvoid>(static_cast<uintptr_t>(4096)), pUserData);
	return bAccepted;
}

KitchenSink_uint32 CProcessor::Query(const KitchenSink::QueryCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint32 nValue)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	KitchenSink_uint32 nDoubled = 0;
	bool bKnown = false;
	pCallback(nValue, &nDoubled, &bKnown, pUserData);
	return bKnown ? nDoubled : 0;
}

KitchenSink_uint64 CProcessor::TwoCallbacks(const KitchenSink::TransformCallback pFirst, const KitchenSink::CheckCallback pSecond, const KitchenSink_pvoid pUserData, const KitchenSink_uint32 nValue)
{
	if (pFirst == nullptr || pSecond == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	KitchenSink_uint32 nTransformed = 0;
	pFirst(nValue, pUserData, &nTransformed);
	bool bAccepted = false;
	pSecond(nValue, pUserData, &bAccepted);
	return (KitchenSink_uint64)nTransformed + (bAccepted ? 1000 : 0);
}

KitchenSink_uint32 CProcessor::NotifyObject(const KitchenSink::ObjectCallback pCallback, const KitchenSink_pvoid pUserData)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	// Like a library that owns an object and lends its handle to a callback: a callback that wants to keep the
	// object has to acquire it, which keeps it alive after the library released its own reference
	CCounter * pCounter = new CCounter();
	KitchenSink_uint32 nNext = 0;
	try {
		for (int i = 0; i < 41; i++)
			pCounter->Increment();
		IBase * pHandle = pCounter;
		pCallback(pHandle, pUserData);
		nNext = pCounter->Increment();
	}
	catch (...) {
		IBase::ReleaseBaseClassInterface(pCounter);
		throw;
	}
	IBase::ReleaseBaseClassInterface(pCounter);
	return nNext;
}

void CProcessor::AddNamedCallback(const std::string & sName, const KitchenSink::TransformCallback pCallback, const KitchenSink_pvoid pUserData)
{
	if (sName.empty())
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	if (pCallback == nullptr)
		m_NamedCallbacks.erase(sName);
	else
		m_NamedCallbacks[sName] = std::make_pair(pCallback, pUserData);
}

KitchenSink_uint32 CProcessor::CallNamed(const std::string & sName, const KitchenSink_uint32 nValue)
{
	auto iEntry = m_NamedCallbacks.find(sName);
	if (iEntry == m_NamedCallbacks.end())
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	KitchenSink_uint32 nResult = 0;
	iEntry->second.first(nValue, iEntry->second.second, &nResult);
	return nResult;
}

KitchenSink_uint32 CProcessor::LendBuffer(const KitchenSink::MemoryCallback pCallback, const KitchenSink_pvoid pUserData)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	std::vector<KitchenSink_uint8> bytes = { 1, 2, 3, 4 };
	pCallback(static_cast<KitchenSink_uint64>(reinterpret_cast<uintptr_t>(bytes.data())), bytes.size(), pUserData);
	KitchenSink_uint32 nSum = 0;
	for (auto nByte : bytes)
		nSum += nByte;
	return nSum;
}

void CProcessor::TransformBytes(const KitchenSink::BufferCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint64 nInputBufferSize, const KitchenSink_uint8 * pInputBuffer, KitchenSink_uint64 nOutputBufferSize, KitchenSink_uint64* pOutputNeededCount, KitchenSink_uint8 * pOutputBuffer)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	// Step 1: ask the callback how many bytes it will produce
	KitchenSink_uint64 nNeeded = 0;
	KitchenSink_uint64 nStatus = 0;
	pCallback(nInputBufferSize, pInputBuffer, 0, &nNeeded, nullptr, pUserData, &nStatus);
	if (nStatus == 0 && nNeeded != 0)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	if (pOutputNeededCount)
		*pOutputNeededCount = nNeeded;
	if (pOutputBuffer == nullptr)
		return;
	if (nOutputBufferSize < nNeeded)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_BUFFERTOOSMALL);
	// Step 2: let it write the bytes
	nStatus = 0;
	pCallback(nInputBufferSize, pInputBuffer, nNeeded, nullptr, pOutputBuffer, pUserData, &nStatus);
	if (nStatus != nNeeded)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
}

void CProcessor::TransformBytesAnnounced(const KitchenSink::BufferCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint64 nInputBufferSize, const KitchenSink_uint8 * pInputBuffer, KitchenSink_uint64 nOutputBufferSize, KitchenSink_uint64* pOutputNeededCount, KitchenSink_uint8 * pOutputBuffer)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	KitchenSink_uint64 nNeeded = 0;
	KitchenSink_uint64 nStatus = 0;
	pCallback(nInputBufferSize, pInputBuffer, 0, &nNeeded, nullptr, pUserData, &nStatus);
	if (pOutputNeededCount)
		*pOutputNeededCount = nNeeded;
	if (pOutputBuffer == nullptr)
		return;
	if (nOutputBufferSize < nNeeded)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_BUFFERTOOSMALL);
	// The buffer holds nNeeded bytes, but the capacity that is passed is the size of the input
	std::vector<KitchenSink_uint8> buffer(static_cast<size_t>(nNeeded), 0);
	nStatus = 0;
	pCallback(nInputBufferSize, pInputBuffer, nInputBufferSize, nullptr, buffer.data(), pUserData, &nStatus);
	if (nStatus != nNeeded)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	std::copy(buffer.begin(), buffer.end(), pOutputBuffer);
}

void CProcessor::FillValues(const KitchenSink::FillCallback pCallback, const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint32 * pValuesBuffer)
{
	if (pCallback == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	IBase * pHandle = this;
	KitchenSink_uint64 nNeeded = 0;
	pCallback(pHandle, nCount, 0, &nNeeded, nullptr);
	if (pValuesNeededCount)
		*pValuesNeededCount = nNeeded;
	if (pValuesBuffer == nullptr)
		return;
	if (nValuesBufferSize < nNeeded)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	pCallback(pHandle, nCount, nNeeded, nullptr, pValuesBuffer);
}
