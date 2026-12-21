/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CCounter

*/

#include "kitchensink_counter.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;

/*************************************************************************************************************************
 Class definition of CCounter 
**************************************************************************************************************************/

KitchenSink_uint32 CCounter::Increment()
{
	return ++m_nValue;
}

