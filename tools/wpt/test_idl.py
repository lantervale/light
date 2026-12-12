import unittest

import idl


class PartialInterfaces(unittest.TestCase):
    def test_a_partial_interface_adds_to_the_one_already_read(self):
        dom = idl.table("interface Element : Node {\n  DOMString? getAttribute(DOMString name);\n};")
        typed = idl.table("partial interface Element {\n  [SameObject] StylePropertyMapReadOnly computedStyleMap();\n};")

        merged = idl.merge(dom["Element"], typed["Element"])

        self.assertEqual(merged["ops"], {"getAttribute": 1, "computedStyleMap": 0})

    def test_an_interface_read_once_is_kept_whole(self):
        dom = idl.table("interface Text : CharacterData {\n  Text splitText(unsigned long offset);\n};")

        merged = idl.merge({}, dom["Text"])

        self.assertEqual(merged, {"ops": {"splitText": 1}, "parent": "CharacterData"})


class Iterables(unittest.TestCase):
    def test_an_iterable_of_pairs_is_marked(self):
        rows = idl.table("interface Map {\n  iterable<USVString, sequence<Value>>;\n};")

        self.assertTrue(rows["Map"]["pairs"])

    def test_an_iterable_of_values_is_not(self):
        rows = idl.table("interface List {\n  iterable<Value>;\n};")

        self.assertNotIn("pairs", rows["List"])


SOURCE = """
interface SVGFEBlendElement : SVGElement {
  const unsigned short SVG_FEBLEND_MODE_NORMAL = 1;
  [SameObject] readonly attribute SVGAnimatedString in1;
  [SameObject] readonly attribute SVGAnimatedEnumeration mode;
};

interface mixin SVGFilterPrimitiveStandardAttributes {
  [SameObject] readonly attribute SVGAnimatedLength x;
  [SameObject] readonly attribute SVGAnimatedString result;
};

SVGFEBlendElement includes SVGFilterPrimitiveStandardAttributes;

interface Plain {
  attribute DOMString name;
};
"""



class SVGFilters(unittest.TestCase):
    def test_an_interface_says_its_parent(self):
        row = idl.table(SOURCE)["SVGFEBlendElement"]

        self.assertEqual("SVGElement", row["parent"])

    def test_an_svg_animated_attribute_says_its_kind_mixins_included(self):
        row = idl.table(SOURCE)["SVGFEBlendElement"]

        want = {"in1": "String", "mode": "Enumeration", "x": "Length", "result": "String"}
        self.assertEqual(want, row["animated"])

    def test_an_interface_of_no_animated_value_and_no_parent_says_neither(self):
        row = idl.table(SOURCE)["Plain"]

        self.assertNotIn("animated", row)
        self.assertNotIn("parent", row)



if __name__ == "__main__":
    unittest.main()
