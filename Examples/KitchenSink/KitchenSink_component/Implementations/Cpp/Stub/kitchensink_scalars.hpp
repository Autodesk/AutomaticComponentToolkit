/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CScalars

*/


#ifndef __KITCHENSINK_SCALARS
#define __KITCHENSINK_SCALARS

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
 Class declaration of CScalars 
**************************************************************************************************************************/

class CScalars : public virtual IScalars, public virtual CBase {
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

	KitchenSink_double AddAll(const bool bBoolValue, const KitchenSink_uint8 nUInt8Value, const KitchenSink_uint16 nUInt16Value, const KitchenSink_uint32 nUInt32Value, const KitchenSink_uint64 nUInt64Value, const KitchenSink_int8 nInt8Value, const KitchenSink_int16 nInt16Value, const KitchenSink_int32 nInt32Value, const KitchenSink_int64 nInt64Value, const KitchenSink_single fSingleValue, const KitchenSink_double dDoubleValue) override;

	void EchoAll(const bool bBoolValue, const KitchenSink_uint8 nUInt8Value, const KitchenSink_uint16 nUInt16Value, const KitchenSink_uint32 nUInt32Value, const KitchenSink_uint64 nUInt64Value, const KitchenSink_int8 nInt8Value, const KitchenSink_int16 nInt16Value, const KitchenSink_int32 nInt32Value, const KitchenSink_int64 nInt64Value, const KitchenSink_single fSingleValue, const KitchenSink_double dDoubleValue, bool & bOutBoolValue, KitchenSink_uint8 & nOutUInt8Value, KitchenSink_uint16 & nOutUInt16Value, KitchenSink_uint32 & nOutUInt32Value, KitchenSink_uint64 & nOutUInt64Value, KitchenSink_int8 & nOutInt8Value, KitchenSink_int16 & nOutInt16Value, KitchenSink_int32 & nOutInt32Value, KitchenSink_int64 & nOutInt64Value, KitchenSink_single & fOutSingleValue, KitchenSink_double & dOutDoubleValue) override;

	bool NegateBool(const bool bValue) override;

	KitchenSink_uint64 EchoUInt64(const KitchenSink_uint64 nValue) override;

	KitchenSink_int64 EchoInt64(const KitchenSink_int64 nValue) override;

	KitchenSink_pvoid EchoPointer(const KitchenSink_pvoid pValue) override;

	void EchoPointerOut(const KitchenSink_pvoid pValue, KitchenSink_pvoid & pResult) override;

	KitchenSink_uint32 Concat(const std::string & sLeft, const std::string & sRight, std::string & sJoined) override;

	std::string EchoString(const std::string & sValue) override;

	void ThrowError(const bool bFail) override;

	void NoParams() override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_SCALARS
