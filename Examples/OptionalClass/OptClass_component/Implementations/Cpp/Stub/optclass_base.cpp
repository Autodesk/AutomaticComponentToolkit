/*++

Copyright (C) 2019 ACT Developers


Abstract: This is a stub class definition of CBase

*/

#include "optclass_base.hpp"
#include "optclass_interfaceexception.hpp"

// Include custom headers here.


using namespace OptClass::Impl;

/*************************************************************************************************************************
 Class definition of CBase 
**************************************************************************************************************************/

bool CBase::GetLastErrorMessage(std::string & sErrorMessage)
{
	if (m_pErrors && !m_pErrors->empty()) {
		sErrorMessage = m_pErrors->back();
		return true;
	} else {
		sErrorMessage = "";
		return false;
	}
}

void CBase::ClearErrorMessages()
{
	m_pErrors.reset();
}

void CBase::RegisterErrorMessage(const std::string & sErrorMessage)
{
	if (!m_pErrors) {
		m_pErrors.reset(new std::list<std::string>());
	}
	m_pErrors->clear();
	m_pErrors->push_back(sErrorMessage);
}

void CBase::IncRefCount()
{
	++m_nReferenceCount;
}

bool CBase::DecRefCount()
{
	m_nReferenceCount--;
	if (!m_nReferenceCount) {
		delete this;
		return true;
	}
	return false;
}

OptClass_uint64 CBase::ClassTypeId()
{
	return 0x6F9FB3357292E61CUL; // First 64 bits of SHA1 of a string: "OptClass::Base"
}
