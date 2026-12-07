.. _release_notes:

.. meta::
   :description: Release notes and upgrade instructions for Workshop and
                 SDKcraft, including new features, bug fixes, and
                 version-specific guidance.

Release notes and upgrade instructions
======================================

Each version brings new features, bug fixes,
and occasionally backwards-incompatible changes.

Where necessary,
these release notes also include specific upgrade instructions for each version.
For additional guidance, see the
:ref:`general instructions on preparing for and performing an upgrade
<release_upgrade>`.


Releases
--------

.. toctree::
   :hidden:

   Workshop 0.9.11 <v0.9.11>
   Workshop 0.9.10 <v0.9.10>
   Workshop 0.9.9 <v0.9.9>
   Workshop 0.9.8 <v0.9.8>
   Workshop 0.9.7 <v0.9.7>
   Workshop 0.9.6 <v0.9.6>
   Workshop 0.9.5 <v0.9.5>
   Workshop 0.9.4 <v0.9.4>
   Workshop 0.9.3 <v0.9.3>
   Workshop 0.9.2 <v0.9.2>
   Workshop 0.9.1 <v0.9.1>
   Workshop v0.9.0 <v0.9.0>


A complete |ws_markup| installation comprises two snaps:

- :program:`workshop` is designed for common users.
- :program:`sdkcraft` is intended for SDK publishers.


Both are available for :samp:`amd64` and :samp:`arm64`.
|sdk_markup| is released independently, and only when it has changes,
so its version can trail |ws_markup|:

.. list-table::
   :header-rows: 1

   * - |ws_markup|
     - |sdk_markup|
   * - 0.9.11
     - 0.9.5
   * - 0.9.10
     - 0.9.4
   * - 0.9.9
     - 0.9.4
   * - 0.9.8
     - 0.9.4
   * - 0.9.7
     - 0.9.3
   * - 0.9.6
     - 0.9.3
   * - 0.9.5
     - 0.9.3
   * - 0.9.4
     - 0.9.2
   * - 0.9.3
     - 0.9.2
   * - 0.9.2
     - 0.9.1
   * - 0.9.1
     - 0.9.1
   * - v0.9.0
     - 0.1.14


Latest version
~~~~~~~~~~~~~~

- :doc:`Workshop 0.9.11 <v0.9.11>`


Previous versions
~~~~~~~~~~~~~~~~~

.. note::

   These versions are no longer supported.

- :doc:`Workshop 0.9.10 <v0.9.10>`
- :doc:`Workshop 0.9.9 <v0.9.9>`
- :doc:`Workshop 0.9.8 <v0.9.8>`
- :doc:`Workshop 0.9.7 <v0.9.7>`
- :doc:`Workshop 0.9.6 <v0.9.6>`
- :doc:`Workshop 0.9.5 <v0.9.5>`
- :doc:`Workshop 0.9.4 <v0.9.4>`
- :doc:`Workshop 0.9.3 <v0.9.3>`
- :doc:`Workshop 0.9.2 <v0.9.2>`
- :doc:`Workshop 0.9.1 <v0.9.1>`
- :doc:`Workshop v0.9.0 <v0.9.0>`
- `Workshop v0.1.30 <https://github.com/canonical/workshop/releases/tag/v0.1.30>`_
- `SDKcraft 0.1.14 <https://github.com/canonical/sdkcraft/releases/tag/0.1.14>`_


.. _release_policy:

Release policy and schedule
---------------------------

Our release cadence is biweekly, aligned with our development methodology.
Releases follow the `semantic versioning <https://semver.org/>`_ scheme.


Long-term support
~~~~~~~~~~~~~~~~~

We only provide support for the latest versions of |ws_markup| and |sdk_markup|.
If you encounter issues with an older version,
we recommend upgrading to the latest release first;
see the next section for guidance.


.. _release_upgrade:

Upgrade instructions
--------------------

Refresh the snaps using the
`--classic <https://snapcraft.io/docs/install-modes/>`_ option:

.. code-block:: console

   $ sudo snap refresh --classic workshop
   $ sudo snap refresh --classic sdkcraft


For prerequisites and other details, see the `Installation
<https://github.com/canonical/workshop?tab=readme-ov-file#installation>`_
section on GitHub, or follow the :ref:`tut_get_started` tutorial section.
