/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CEnums

*/


#ifndef __KITCHENSINK_ENUMS
#define __KITCHENSINK_ENUMS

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
 Class declaration of CEnums 
**************************************************************************************************************************/

class CEnums : public virtual IEnums, public virtual CBase {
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

	KitchenSink::eColor NextColor(const KitchenSink::eColor eValue) override;

	void EchoLevel(const KitchenSink::eLevel eValue, KitchenSink::eLevel & eResult) override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_ENUMS
