package main

import "encoding/xml"

type ApiResponse struct {
	XMLName         xml.Name        `xml:"ApiResponse"`
	Status          string          `xml:"Status,attr"`
	CommandResponse CommandResponse `xml:"CommandResponse"`
}
type CommandResponse struct {
	Type                string              `xml:"Type,attr"`
	DomainGetListResult DomainGetListResult `xml:"DomainGetListResult"`
}
type DomainGetListResult struct {
	Domain []Domain `xml:"Domain"`
}
type Domain struct {
	ID         string `xml:"ID,attr"`
	Name       string `xml:"Name,attr"`
	User       string `xml:"User,attr"`
	Created    string `xml:"Created,attr"`
	Expires    string `xml:"Expires,attr"`
	IsExpired  string `xml:"IsExpired,attr"`
	IsLocked   string `xml:"IsLocked,attr"`
	AutoRenew  string `xml:"AutoRenew,attr"`
	WhoisGuard string `xml:"WhoisGuard,attr"`
	IsPremium  string `xml:"IsPremium,attr"`
	IsOurDNS   string `xml:"IsOurDNS,attr"`
}
