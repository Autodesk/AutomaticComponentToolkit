/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CTriangle3

*/

#include "kitchensink_triangle3.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;
#include <cmath>

/*************************************************************************************************************************
 Class definition of CTriangle3 
**************************************************************************************************************************/

KitchenSink_double CTriangle3::GetHeight()
{
	return m_dSideLength * std::sqrt(3.0) / 2.0;
}

