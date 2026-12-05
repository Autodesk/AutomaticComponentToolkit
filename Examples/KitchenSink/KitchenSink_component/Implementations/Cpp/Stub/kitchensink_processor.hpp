/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CProcessor

*/


#ifndef __KITCHENSINK_PROCESSOR
#define __KITCHENSINK_PROCESSOR

#include "kitchensink_interfaces.hpp"

// Parent classes
#include "kitchensink_base.hpp"
#include <map>
#include <string>
#include <utility>
#ifdef _MSC_VER
#pragma warning(push)
#pragma warning(disable : 4250)
#endif

// Include custom headers here.


namespace KitchenSink {
namespace Impl {


/*************************************************************************************************************************
 Class declaration of CProcessor 
**************************************************************************************************************************/

class CProcessor : public virtual IProcessor, public virtual CBase {
private:

	/**
	* Put private members here.
	*/

	KitchenSink::ProgressCallback m_pProgressCallback = nullptr;
	KitchenSink_pvoid m_pProgressUserData = nullptr;
	std::map<std::string, std::pair<KitchenSink::TransformCallback, KitchenSink_pvoid>> m_NamedCallbacks;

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

	void SetProgressCallback(const KitchenSink::ProgressCallback pProgressCallback, const KitchenSink_pvoid pUserData) override;

	KitchenSink_uint32 Run() override;

	KitchenSink_uint64 TransformAll(const KitchenSink::TransformCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint64 nValuesBufferSize, const KitchenSink_uint32 * pValuesBuffer) override;

	bool AskCallback(const KitchenSink::OutParamCallback pCallback, const KitchenSink_single fInput) override;

	bool Notify(const KitchenSink::DescribeCallback pCallback, const KitchenSink_pvoid pUserData) override;

	KitchenSink_uint32 Query(const KitchenSink::QueryCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint32 nValue) override;

	KitchenSink_uint64 TwoCallbacks(const KitchenSink::TransformCallback pFirst, const KitchenSink::CheckCallback pSecond, const KitchenSink_pvoid pUserData, const KitchenSink_uint32 nValue) override;

	KitchenSink_uint32 NotifyObject(const KitchenSink::ObjectCallback pCallback, const KitchenSink_pvoid pUserData) override;

	void AddNamedCallback(const std::string & sName, const KitchenSink::TransformCallback pCallback, const KitchenSink_pvoid pUserData) override;

	KitchenSink_uint32 CallNamed(const std::string & sName, const KitchenSink_uint32 nValue) override;

	KitchenSink_uint32 LendBuffer(const KitchenSink::MemoryCallback pCallback, const KitchenSink_pvoid pUserData) override;

	void TransformBytes(const KitchenSink::BufferCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint64 nInputBufferSize, const KitchenSink_uint8 * pInputBuffer, KitchenSink_uint64 nOutputBufferSize, KitchenSink_uint64* pOutputNeededCount, KitchenSink_uint8 * pOutputBuffer) override;

	void TransformBytesAnnounced(const KitchenSink::BufferCallback pCallback, const KitchenSink_pvoid pUserData, const KitchenSink_uint64 nInputBufferSize, const KitchenSink_uint8 * pInputBuffer, KitchenSink_uint64 nOutputBufferSize, KitchenSink_uint64* pOutputNeededCount, KitchenSink_uint8 * pOutputBuffer) override;

	void FillValues(const KitchenSink::FillCallback pCallback, const KitchenSink_uint32 nCount, KitchenSink_uint64 nValuesBufferSize, KitchenSink_uint64* pValuesNeededCount, KitchenSink_uint32 * pValuesBuffer) override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_PROCESSOR
