/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CEnums

*/

#include "kitchensink_enums.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;

/*************************************************************************************************************************
 Class definition of CEnums 
**************************************************************************************************************************/

KitchenSink::eColor CEnums::NextColor(const KitchenSink::eColor eValue)
{
	return (KitchenSink::eColor)(((int)eValue + 1) % 3);
}

void CEnums::EchoLevel(const KitchenSink::eLevel eValue, KitchenSink::eLevel & eResult)
{
	eResult = eValue;
}

