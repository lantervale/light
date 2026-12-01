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

        self.assertEqual(merged, {"ops": {"splitText": 1}})


class Iterables(unittest.TestCase):
    def test_an_iterable_of_pairs_is_marked(self):
        rows = idl.table("interface Map {\n  iterable<USVString, sequence<Value>>;\n};")

        self.assertTrue(rows["Map"]["pairs"])

    def test_an_iterable_of_values_is_not(self):
        rows = idl.table("interface List {\n  iterable<Value>;\n};")

        self.assertNotIn("pairs", rows["List"])


if __name__ == "__main__":
    unittest.main()
