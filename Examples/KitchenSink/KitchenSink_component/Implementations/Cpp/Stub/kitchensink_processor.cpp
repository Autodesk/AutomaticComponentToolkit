/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CProcessor

*/

#include "kitchensink_processor.hpp"
#include "kitchensink_interfaceexception.hpp"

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

void CProcessor::SetObjectCallback(const KitchenSink::ObjectCallback pCallback, const KitchenSink_pvoid pUserData)
{
	// stored only to have a method with a callback that takes a class parameter
	m_pObjectCallback = pCallback;
	m_pObjectUserData = pUserData;
}
