/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CArrays

*/

#include "kitchensink_arrays.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;

namespace {
	// Implements the two-phase buffer protocol: report the needed count, and fill the buffer if one is given
	template <typename T, typename Generator>
	void fillBuffer(KitchenSink_uint64 nCount, KitchenSink_uint64 nBufferSize, KitchenSink_uint64 * pNeededCount, T * pBuffer, Generator generator)
	{
		if (pNeededCount)
			*pNeededCount = nCount;
		if (pBuffer) {
			if (nBufferSize < nCount)
				throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_BUFFERTOOSMALL);
			for (KitchenSink_uint64 i = 0; i < nCount; i++)
				pBuffer[i] = generator(i);
		}
	}

	template <typename T, typename Accumulator>
	Accumulator sumBuffer(KitchenSink_uint64 nSize, const T * pBuffer)
	{
		Accumulator result = 0;
		for (KitchenSink_uint64 i = 0; i < nSize; i++)
			result += pBuffer[i];
		return result;
	}
}

/*************************************************************************************************************************
 Class definition of CArrays 
**************************************************************************************************************************/

KitchenSink_uint64 CArrays::SumUInt8(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint8 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_uint8, KitchenSink_uint64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_uint64 CArrays::SumUInt16(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint16 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_uint16, KitchenSink_uint64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_uint64 CArrays::SumUInt32(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint32 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_uint32, KitchenSink_uint64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_uint64 CArrays::SumUInt64(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint64 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_uint64, KitchenSink_uint64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_int64 CArrays::SumInt8(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int8 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_int8, KitchenSink_int64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_int64 CArrays::SumInt16(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int16 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_int16, KitchenSink_int64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_int64 CArrays::SumInt32(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int32 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_int32, KitchenSink_int64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_int64 CArrays::SumInt64(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int64 * pValuesBuffer)
{
	return sumBuffer<KitchenSink_int64, KitchenSink_int64>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_double CArrays::SumSingle(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_single * pValuesBuffer)
{
	return sumBuffer<KitchenSink_single, KitchenSink_double>(nValuesBufferSize, pValuesBuffer);
}

KitchenSink_double CArrays::SumDouble(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_double * pValuesBuffer)
{
	return sumBuffer<KitchenSink_double, KitchenSink_double>(nValuesBufferSize, pValuesBuffer);
}

void CArrays::CountUpUInt8(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint8 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_uint8)i; });
}

void CArrays::CountUpUInt16(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint16 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_uint16)i; });
}

void CArrays::CountUpUInt32(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint32 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_uint32)i; });
}

void CArrays::CountUpUInt64(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint64 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_uint64)i; });
}

void CArrays::CountUpInt8(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int8 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_int8)i; });
}

void CArrays::CountUpInt16(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int16 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_int16)i; });
}

void CArrays::CountUpInt32(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int32 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_int32)i; });
}

void CArrays::CountUpInt64(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int64 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_int64)i; });
}

void CArrays::CountUpSingle(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_single * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_single)i; });
}

void CArrays::CountUpDouble(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_double * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) { return (KitchenSink_double)i; });
}

KitchenSink_uint32 CArrays::ReverseUInt8(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint8 * pValuesBuffer, KitchenSink_uint64 nReversedBufferSize, KitchenSink_uint64* pReversedNeededCount, KitchenSink_uint8 * pReversedBuffer)
{
	fillBuffer(nValuesBufferSize, nReversedBufferSize, pReversedNeededCount, pReversedBuffer,
		[&](KitchenSink_uint64 i) { return pValuesBuffer[nValuesBufferSize - 1 - i]; });
	return (KitchenSink_uint32)nValuesBufferSize;
}

KitchenSink::sVec3 CArrays::SumVec3(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink::sVec3 * pValuesBuffer)
{
	KitchenSink::sVec3 result = { { 0, 0, 0 } };
	for (KitchenSink_uint64 i = 0; i < nValuesBufferSize; i++)
		for (int k = 0; k < 3; k++)
			result.m_Coordinates[k] += pValuesBuffer[i].m_Coordinates[k];
	return result;
}

void CArrays::MakeVec3Grid(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sVec3 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) {
		KitchenSink::sVec3 v = { { (float)i, (float)(2 * i), (float)(3 * i) } };
		return v;
	});
}

void CArrays::MakeVec2Grid(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sVec2 * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) {
		KitchenSink::sVec2 v = { { (float)i, (float)(2 * i) } };
		return v;
	});
}

void CArrays::MakeTriangles(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sTriangle * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) {
		KitchenSink::sTriangle v = { { (KitchenSink_uint32)i, (KitchenSink_uint32)(i + 1), (KitchenSink_uint32)(i + 2) } };
		return v;
	});
}

KitchenSink_uint64 CArrays::SumTriangles(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink::sTriangle * pValuesBuffer)
{
	KitchenSink_uint64 result = 0;
	for (KitchenSink_uint64 i = 0; i < nValuesBufferSize; i++)
		for (int k = 0; k < 3; k++)
			result += pValuesBuffer[i].m_Indices[k];
	return result;
}

void CArrays::MakeTransforms(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sTransform * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) {
		KitchenSink::sTransform v;
		for (int c = 0; c < 3; c++)
			for (int r = 0; r < 4; r++)
				v.m_Fields[c][r] = (float)i;
		return v;
	});
}

void CArrays::MakeMixed(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sMixed * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) {
		KitchenSink::sMixed v;
		v.m_Id = (KitchenSink_uint32)i;
		v.m_Weight = (double)i / 2.0;
		v.m_Active = (i % 2) == 1;
		v.m_Tint = (KitchenSink::eColor)(i % 3);
		return v;
	});
}

KitchenSink_double CArrays::SumMixedWeights(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink::sMixed * pValuesBuffer)
{
	KitchenSink_double result = 0;
	for (KitchenSink_uint64 i = 0; i < nValuesBufferSize; i++)
		if (pValuesBuffer[i].m_Active)
			result += pValuesBuffer[i].m_Weight;
	return result;
}

void CArrays::MakeBeams(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sBeam * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) {
		KitchenSink::sBeam v;
		v.m_Indices[0] = (KitchenSink_uint32)i;
		v.m_Indices[1] = (KitchenSink_uint32)(i + 1);
		v.m_Radii[0] = 1.0;
		v.m_Radii[1] = 2.0;
		v.m_CapModes[0] = KitchenSink::eLevel::Low;
		v.m_CapModes[1] = KitchenSink::eLevel::High;
		return v;
	});
}

void CArrays::MakeAllScalars(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sAllScalars * pValuesBuffer)
{
	fillBuffer(nCount, nValuesBufferSize, pValuesNeededCount, pValuesBuffer, [](KitchenSink_uint64 i) {
		KitchenSink::sAllScalars v;
		v.m_BoolValue = (i % 2) == 1;
		v.m_UInt8Value = (KitchenSink_uint8)i;
		v.m_UInt16Value = (KitchenSink_uint16)i;
		v.m_UInt32Value = (KitchenSink_uint32)i;
		v.m_UInt64Value = i;
		v.m_Int8Value = (KitchenSink_int8)i;
		v.m_Int16Value = (KitchenSink_int16)i;
		v.m_Int32Value = (KitchenSink_int32)i;
		v.m_Int64Value = (KitchenSink_int64)i;
		v.m_SingleValue = (float)i;
		v.m_DoubleValue = (double)i;
		v.m_PointerValue = reinterpret_cast<KitchenSink_pvoid>((uintptr_t)i);
		return v;
	});
}

void CArrays::EmptyVec3(KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sVec3 * pValuesBuffer)
{
	if (pValuesNeededCount)
		*pValuesNeededCount = 0;
}

void CArrays::EmptyUInt32(KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint32 * pValuesBuffer)
{
	if (pValuesNeededCount)
		*pValuesNeededCount = 0;
}

