/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CTriangle3

*/


#ifndef __KITCHENSINK_TRIANGLE3
#define __KITCHENSINK_TRIANGLE3

#include "kitchensink_interfaces.hpp"

// Parent classes
#include "kitchensink_polygon.hpp"
#ifdef _MSC_VER
#pragma warning(push)
#pragma warning(disable : 4250)
#endif

// Include custom headers here.


namespace KitchenSink {
namespace Impl {


/*************************************************************************************************************************
 Class declaration of CTriangle3 
**************************************************************************************************************************/

class CTriangle3 : public virtual ITriangle3, public virtual CPolygon {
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

	KitchenSink_double GetHeight() override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_TRIANGLE3
