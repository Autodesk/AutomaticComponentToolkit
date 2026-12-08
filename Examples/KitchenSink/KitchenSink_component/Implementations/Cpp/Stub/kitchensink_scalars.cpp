/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CScalars

*/

#include "kitchensink_scalars.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;

/*************************************************************************************************************************
 Class definition of CScalars 
**************************************************************************************************************************/

KitchenSink_double CScalars::AddAll(const bool bBoolValue, const KitchenSink_uint8 nUInt8Value, const KitchenSink_uint16 nUInt16Value, const KitchenSink_uint32 nUInt32Value, const KitchenSink_uint64 nUInt64Value, const KitchenSink_int8 nInt8Value, const KitchenSink_int16 nInt16Value, const KitchenSink_int32 nInt32Value, const KitchenSink_int64 nInt64Value, const KitchenSink_single fSingleValue, const KitchenSink_double dDoubleValue)
{
	return (bBoolValue ? 1.0 : 0.0) + nUInt8Value + nUInt16Value + nUInt32Value + (double)nUInt64Value
		+ nInt8Value + nInt16Value + nInt32Value + (double)nInt64Value + fSingleValue + dDoubleValue;
}

void CScalars::EchoAll(const bool bBoolValue, const KitchenSink_uint8 nUInt8Value, const KitchenSink_uint16 nUInt16Value, const KitchenSink_uint32 nUInt32Value, const KitchenSink_uint64 nUInt64Value, const KitchenSink_int8 nInt8Value, const KitchenSink_int16 nInt16Value, const KitchenSink_int32 nInt32Value, const KitchenSink_int64 nInt64Value, const KitchenSink_single fSingleValue, const KitchenSink_double dDoubleValue, bool & bOutBoolValue, KitchenSink_uint8 & nOutUInt8Value, KitchenSink_uint16 & nOutUInt16Value, KitchenSink_uint32 & nOutUInt32Value, KitchenSink_uint64 & nOutUInt64Value, KitchenSink_int8 & nOutInt8Value, KitchenSink_int16 & nOutInt16Value, KitchenSink_int32 & nOutInt32Value, KitchenSink_int64 & nOutInt64Value, KitchenSink_single & fOutSingleValue, KitchenSink_double & dOutDoubleValue)
{
	bOutBoolValue = bBoolValue;
	nOutUInt8Value = nUInt8Value;
	nOutUInt16Value = nUInt16Value;
	nOutUInt32Value = nUInt32Value;
	nOutUInt64Value = nUInt64Value;
	nOutInt8Value = nInt8Value;
	nOutInt16Value = nInt16Value;
	nOutInt32Value = nInt32Value;
	nOutInt64Value = nInt64Value;
	fOutSingleValue = fSingleValue;
	dOutDoubleValue = dDoubleValue;
}

bool CScalars::NegateBool(const bool bValue)
{
	return !bValue;
}

KitchenSink_uint64 CScalars::EchoUInt64(const KitchenSink_uint64 nValue)
{
	return nValue;
}

KitchenSink_int64 CScalars::EchoInt64(const KitchenSink_int64 nValue)
{
	return nValue;
}

KitchenSink_pvoid CScalars::EchoPointer(const KitchenSink_pvoid pValue)
{
	return pValue;
}

void CScalars::EchoPointerOut(const KitchenSink_pvoid pValue, KitchenSink_pvoid & pResult)
{
	pResult = pValue;
}

KitchenSink_uint32 CScalars::Concat(const std::string & sLeft, const std::string & sRight, std::string & sJoined)
{
	sJoined = sLeft + sRight;
	return (KitchenSink_uint32)sJoined.size();
}

std::string CScalars::EchoString(const std::string & sValue)
{
	return sValue;
}

void CScalars::ThrowError(const bool bFail)
{
	if (bFail) {
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	}
}

void CScalars::NoParams()
{
	// intentionally empty
}

