/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CArrays

*/


#ifndef __KITCHENSINK_ARRAYS
#define __KITCHENSINK_ARRAYS

#include "kitchensink_interfaces.hpp"

// Parent classes
#include "kitchensink_base.hpp"
#ifdef _MSC_VER
#pragma warning(push)
#pragma warning(disable : 4250)
#endif

// Include custom headers here.


namespace KitchenSink {
namespace Impl {


/*************************************************************************************************************************
 Class declaration of CArrays 
**************************************************************************************************************************/

class CArrays : public virtual IArrays, public virtual CBase {
private:

	/**
	* Put private members here.
	*/

protected:

	/**
	* Put protected members here.
	*/

public:

	/**
	* Put additional public members here. They will not be visible in the external API.
	*/


	/**
	* Public member functions to implement.
	*/

	KitchenSink_uint64 SumUInt8(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint8 * pValuesBuffer) override;

	KitchenSink_uint64 SumUInt16(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint16 * pValuesBuffer) override;

	KitchenSink_uint64 SumUInt32(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint32 * pValuesBuffer) override;

	KitchenSink_uint64 SumUInt64(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint64 * pValuesBuffer) override;

	KitchenSink_int64 SumInt8(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int8 * pValuesBuffer) override;

	KitchenSink_int64 SumInt16(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int16 * pValuesBuffer) override;

	KitchenSink_int64 SumInt32(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int32 * pValuesBuffer) override;

	KitchenSink_int64 SumInt64(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_int64 * pValuesBuffer) override;

	KitchenSink_double SumSingle(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_single * pValuesBuffer) override;

	KitchenSink_double SumDouble(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_double * pValuesBuffer) override;

	void CountUpUInt8(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint8 * pValuesBuffer) override;

	void CountUpUInt16(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint16 * pValuesBuffer) override;

	void CountUpUInt32(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint32 * pValuesBuffer) override;

	void CountUpUInt64(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint64 * pValuesBuffer) override;

	void CountUpInt8(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int8 * pValuesBuffer) override;

	void CountUpInt16(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int16 * pValuesBuffer) override;

	void CountUpInt32(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int32 * pValuesBuffer) override;

	void CountUpInt64(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_int64 * pValuesBuffer) override;

	void CountUpSingle(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_single * pValuesBuffer) override;

	void CountUpDouble(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_double * pValuesBuffer) override;

	KitchenSink_uint32 ReverseUInt8(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint8 * pValuesBuffer, KitchenSink_uint64 nReversedBufferSize, KitchenSink_uint64* pReversedNeededCount, KitchenSink_uint8 * pReversedBuffer) override;

	KitchenSink::sVec3 SumVec3(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink::sVec3 * pValuesBuffer) override;

	void MakeVec3Grid(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sVec3 * pValuesBuffer) override;

	void MakeVec2Grid(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sVec2 * pValuesBuffer) override;

	void MakeTriangles(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sTriangle * pValuesBuffer) override;

	KitchenSink_uint64 SumTriangles(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink::sTriangle * pValuesBuffer) override;

	void MakeTransforms(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sTransform * pValuesBuffer) override;

	void MakeMixed(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sMixed * pValuesBuffer) override;

	KitchenSink_double SumMixedWeights(const KitchenSink_uint64 nValuesBufferSize, const KitchenSink::sMixed * pValuesBuffer) override;

	void MakeBeams(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sBeam * pValuesBuffer) override;

	void MakeAllScalars(const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sAllScalars * pValuesBuffer) override;

	void EmptyVec3(KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink::sVec3 * pValuesBuffer) override;

	void EmptyUInt32(KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint32 * pValuesBuffer) override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_ARRAYS
