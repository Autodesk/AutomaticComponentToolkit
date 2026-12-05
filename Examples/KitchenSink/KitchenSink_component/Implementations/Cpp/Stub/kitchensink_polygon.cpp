/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CPolygon

*/

#include "kitchensink_polygon.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;

/*************************************************************************************************************************
 Class definition of CPolygon 
**************************************************************************************************************************/

void CPolygon::SetSideLength(const KitchenSink_double dLength)
{
	m_dSideLength = dLength;
}

KitchenSink_double CPolygon::GetPerimeter()
{
	return m_dSideLength * GetCorners();
}

