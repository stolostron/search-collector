/*
IBM Confidential
OCO Source Materials
(C) Copyright IBM Corporation 2019 All Rights Reserved
The source code for this program is not published or otherwise divested of its trade secrets,
irrespective of what has been deposited with the U.S. Copyright Office.
Copyright (c) 2020 Red Hat, Inc.
*/
// Copyright Contributors to the Open Cluster Management project

package transforms

import (
	"fmt"

	policy "open-cluster-management.io/governance-policy-propagator/api/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// PlacementBindingResource ...
type PlacementBindingResource struct {
	node Node
}

// PlacementBindingResourceBuilder ...
func PlacementBindingResourceBuilder(p *policy.PlacementBinding, r *unstructured.Unstructured,
	additionalColumns ...ExtractProperty) *PlacementBindingResource {
	node := transformCommon(p)         // Start off with the common properties
	apiGroupVersion(p.TypeMeta, &node) // add kind, apigroup and version
	// Extract the properties specific to this type
	name := p.PlacementRef.Name
	kind := p.PlacementRef.Kind
	node.Properties["placementpolicy"] = fmt.Sprintf("%s (%s)", name, kind)

	l := len(p.Subjects)
	subjects := make([]string, l)
	for i := 0; i < l; i++ {
		name := p.Subjects[i].Name
		kind := p.Subjects[i].Kind
		subjects[i] = fmt.Sprintf("%s (%s)", name, kind)
	}
	node.Properties["subject"] = subjects

	node = applyDefaultTransformConfig(node, r, additionalColumns...)
	return &PlacementBindingResource{node: node}
}

// BuildNode construct the node for the PlacementBindingResource Resources
func (p PlacementBindingResource) BuildNode() Node {
	return p.node
}

// BuildEdges construct the edges for the PlacementBindingResource Resources
func (p PlacementBindingResource) BuildEdges(ns NodeStore) []Edge {
	//no op for now to implement interface
	return []Edge{}
}
