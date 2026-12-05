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

