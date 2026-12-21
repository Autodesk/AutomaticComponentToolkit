/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CStructs

*/


#ifndef __KITCHENSINK_STRUCTS
#define __KITCHENSINK_STRUCTS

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
 Class declaration of CStructs 
**************************************************************************************************************************/

class CStructs : public virtual IStructs, public virtual CBase {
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

	KitchenSink::sVec3 ScaleVec3(const KitchenSink::sVec3 Value, const KitchenSink_single fFactor) override;

	void EchoMixed(const KitchenSink::sMixed Value, KitchenSink::sMixed & sResult) override;

	KitchenSink::sBeam EchoBeam(const KitchenSink::sBeam Value) override;

	void EchoAllScalars(const KitchenSink::sAllScalars Value, KitchenSink::sAllScalars & sResult) override;

	KitchenSink::sTransform IdentityTransform() override;

	KitchenSink::sTransform DoubleTransform(const KitchenSink::sTransform Value, KitchenSink_single & fSum) override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_STRUCTS
