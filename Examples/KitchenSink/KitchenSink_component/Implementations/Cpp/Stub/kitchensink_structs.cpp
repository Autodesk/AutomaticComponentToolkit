/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CStructs

*/

#include "kitchensink_structs.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;

/*************************************************************************************************************************
 Class definition of CStructs 
**************************************************************************************************************************/

KitchenSink::sVec3 CStructs::ScaleVec3(const KitchenSink::sVec3 Value, const KitchenSink_single fFactor)
{
	KitchenSink::sVec3 result;
	for (int i = 0; i < 3; i++)
		result.m_Coordinates[i] = Value.m_Coordinates[i] * fFactor;
	return result;
}

void CStructs::EchoMixed(const KitchenSink::sMixed Value, KitchenSink::sMixed & sResult)
{
	sResult = Value;
}

KitchenSink::sBeam CStructs::EchoBeam(const KitchenSink::sBeam Value)
{
	return Value;
}

void CStructs::EchoAllScalars(const KitchenSink::sAllScalars Value, KitchenSink::sAllScalars & sResult)
{
	sResult = Value;
}

KitchenSink::sTransform CStructs::IdentityTransform()
{
	KitchenSink::sTransform result;
	for (int c = 0; c < 3; c++)
		for (int r = 0; r < 4; r++)
			result.m_Fields[c][r] = (c == r) ? 1.0f : 0.0f;
	return result;
}

KitchenSink::sTransform CStructs::DoubleTransform(const KitchenSink::sTransform Value, KitchenSink_single & fSum)
{
	KitchenSink::sTransform result;
	fSum = 0;
	for (int c = 0; c < 3; c++) {
		for (int r = 0; r < 4; r++) {
			fSum += Value.m_Fields[c][r];
			result.m_Fields[c][r] = Value.m_Fields[c][r] * 2.0f;
		}
	}
	return result;
}

