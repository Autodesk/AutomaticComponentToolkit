/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CSquare

*/

#include "kitchensink_square.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;

/*************************************************************************************************************************
 Class definition of CSquare 
**************************************************************************************************************************/

KitchenSink_double CSquare::GetArea()
{
	return m_dSideLength * m_dSideLength;
}

