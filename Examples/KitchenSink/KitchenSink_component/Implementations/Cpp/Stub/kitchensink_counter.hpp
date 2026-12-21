/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CCounter

*/


#ifndef __KITCHENSINK_COUNTER
#define __KITCHENSINK_COUNTER

#include "kitchensink_interfaces.hpp"

// Parent classes
#include "kitchensink_base.hpp"

#include <atomic>
#ifdef _MSC_VER
#pragma warning(push)
#pragma warning(disable : 4250)
#endif

// Include custom headers here.


namespace KitchenSink {
namespace Impl {


/*************************************************************************************************************************
 Class declaration of CCounter 
**************************************************************************************************************************/

class CCounter : public virtual ICounter, public virtual CBase {
private:

	/**
	* Put private members here.
	*/

	std::atomic<KitchenSink_uint32> m_nValue{0};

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

	KitchenSink_uint32 Increment() override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_COUNTER
