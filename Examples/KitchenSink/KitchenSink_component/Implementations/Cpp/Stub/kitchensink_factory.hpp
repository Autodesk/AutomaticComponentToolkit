/*++

Copyright (C) 2025 Automatic Component Toolkit Developers

All rights reserved.
This component only exists to exercise bindings.

Abstract: This is the class declaration of CFactory

*/


#ifndef __KITCHENSINK_FACTORY
#define __KITCHENSINK_FACTORY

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
 Class declaration of CFactory 
**************************************************************************************************************************/

class CFactory : public virtual IFactory, public virtual CBase {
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

	ISquare * CreateSquare(const KitchenSink_double dSideLength) override;

	IShape * CreateShape(const KitchenSink_uint32 nCorners) override;

	void CreateTriangle(const KitchenSink_double dSideLength, ITriangle3*& pInstance) override;

	std::string Describe(IShape* pInstance) override;

	ISquare * MaybeCreateSquare(const bool bCreate) override;

	void MaybeCreateShape(const bool bCreate, IShape*& pInstance) override;

	bool IsNothing(IShape* pInstance) override;

	KitchenSink::eColor ColorOfShape(IShape* pShape) override;

	bool SameInstance(IShape* pFirst, IShape* pSecond) override;

};

} // namespace Impl
} // namespace KitchenSink

#ifdef _MSC_VER
#pragma warning(pop)
#endif
#endif // __KITCHENSINK_FACTORY
