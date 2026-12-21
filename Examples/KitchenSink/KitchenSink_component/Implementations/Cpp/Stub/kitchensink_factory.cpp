/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is a stub class definition of CFactory

*/

#include "kitchensink_factory.hpp"
#include "kitchensink_interfaceexception.hpp"

// Include custom headers here.


using namespace KitchenSink::Impl;
#include "kitchensink_square.hpp"
#include "kitchensink_triangle3.hpp"

/*************************************************************************************************************************
 Class definition of CFactory 
**************************************************************************************************************************/

ISquare * CFactory::CreateSquare(const KitchenSink_double dSideLength)
{
	CSquare * pSquare = new CSquare();
	pSquare->SetSideLength(dSideLength);
	return pSquare;
}

IShape * CFactory::CreateShape(const KitchenSink_uint32 nCorners)
{
	if (nCorners == 4)
		return new CSquare();
	if (nCorners == 3)
		return new CTriangle3();
	throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
}

void CFactory::CreateTriangle(const KitchenSink_double dSideLength, ITriangle3*& pInstance)
{
	CTriangle3 * pTriangle = new CTriangle3();
	pTriangle->SetSideLength(dSideLength);
	pInstance = pTriangle;
}

std::string CFactory::Describe(IShape* pInstance)
{
	if (pInstance == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	return pInstance->GetName() + " with " + std::to_string(pInstance->GetCorners()) + " corners";
}

ISquare * CFactory::MaybeCreateSquare(const bool bCreate)
{
	if (!bCreate)
		return nullptr;
	return new CSquare();
}

void CFactory::MaybeCreateShape(const bool bCreate, IShape*& pInstance)
{
	pInstance = bCreate ? new CSquare() : nullptr;
}

bool CFactory::IsNothing(IShape* pInstance)
{
	return pInstance == nullptr;
}

KitchenSink::eColor CFactory::ColorOfShape(IShape* pShape)
{
	if (pShape == nullptr)
		throw EKitchenSinkInterfaceException(KITCHENSINK_ERROR_INVALIDPARAM);
	return (dynamic_cast<ISquare*>(pShape) != nullptr) ? KitchenSink::eColor::Green : KitchenSink::eColor::Blue;
}

bool CFactory::SameInstance(IShape* pFirst, IShape* pSecond)
{
	return pFirst == pSecond;
}

