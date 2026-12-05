/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CShape

*/

#include "kitchensink_shape.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;
#include "kitchensink_square.hpp"
#include "kitchensink_triangle3.hpp"

/*************************************************************************************************************************
 Class definition of CShape 
**************************************************************************************************************************/

std::string CShape::GetName()
{
	if (dynamic_cast<CSquare *>(this))
		return "Square";
	if (dynamic_cast<CTriangle3 *>(this))
		return "Triangle";
	return "Shape";
}

KitchenSink_uint32 CShape::GetCorners()
{
	if (dynamic_cast<CSquare *>(this))
		return 4;
	if (dynamic_cast<CTriangle3 *>(this))
		return 3;
	return 0;
}

