/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CPolygon

*/


#ifndef __KITCHENSINK_POLYGON
#define __KITCHENSINK_POLYGON

#include "kitchensink_interfaces.hpp"

// Parent classes
#include "kitchensink_shape.hpp"
#ifdef _MSC_VER
#pragma warning(push)
#pragma warning(disable : 4250)
#endif

// Include custom headers here.


namespace KitchenSink {
namespace Impl {


/*************************************************************************************************************************
 Class declaration of CPolygon 
**************************************************************************************************************************/

class CPolygon : public virtual IPolygon, public virtual CShape {
private:

	/**
	* Put private members here.
	*/

protected:

	/**
	* Put protected members here.
	*/

	KitchenSink_double m_dSideLength = 0.0;

public:

	/**
	* Put additional public members here. They will not be visible in the external API.
	*/


	/**
	* Public member functions to implement.
	*/

	void SetSideLength(const KitchenSink_double dLength) override;

	KitchenSink_double GetPerimeter() override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_POLYGON
